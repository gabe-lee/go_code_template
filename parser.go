package main

import (
	"bytes"
	"os"
)

const (
	OP_UNKNOWN                   string = "UNKNOWN OPERATION"
	OP_CREATE_OUTPUT_DIRECTORIES string = "CREATE OUTPUT DIRECTORIES"
	OP_CREATE_OUTPUT_FILE        string = "CREATE OUTPUT FILE"
	OP_OPEN_INPUT_FILE           string = "OPEN INPUT FILE"
	OP_CLOSE_OUTPUT_FILE         string = "CLOSE OUTPUT FILE"
	OP_WRITE_OUTPUT_BYTE         string = "WRITE OUTPUT BYTE"
	OP_READ_INPUT_BYTE           string = "READ INPUT BYTE"
	OP_TRIM_COMMENT              string = "TRIM COMMAND COMMENT PREFIX"
	// NOFILE                       string = "<no file>"
)

type ParserState uint8

const (
	PZ_INVALID ParserState = iota
	PZ_SOURCE_NORMAL
	PZ_SOURCE_NORMAL_POSSIBLE_COMMENT
	PZ_SOURCE_COMMENT_POSSIBLE_COMMAND
	PZ_SOURCE_COMMENT_NO_COMMAND
	PZ_SOURCE_COMMENT_TERMINAL
	PZ_TRIM_COMMAND_PREFIX
	PZ_COMMAND
	PZ_EXPR
)

const (
	CMD_START byte = '['
	CMD_END   byte = ']'
)

var SingleLineCommentEnds = [...][]byte{
	[]byte{'\r', '\n'},
	[]byte{'\r'},
	[]byte{'\n'},
}

type FileBlock struct {
	fileidx int
	start   int64
	end     int64
	col     uint32
	row     uint32
}

type FileBlockReader struct {
	block     FileBlock
	pos       int64
	last_byte byte
}

type Parser struct {
	opFile               string
	opFileRow            uint32
	opFileCol            uint32
	outFile              *os.File
	outBuffer            *FileWriter
	varmap               *VarMap
	inFiles              []*os.File
	blocks               []FileBlock
	blockStack           []FileBlockReader
	queue                []byte
	lineComment          []byte
	blockCommentStart    []byte
	blockCommentEnd      []byte
	commentMatchPos      int64
	last_byte            byte
	inBlockComment       bool
	matchingLineComment  bool
	matchingBlockComment bool
	state                ParserState
}

func NewParser(varmap *VarMap, opFile string, opFileCol uint32, opFileRow uint32, inputFullPath string, outputDirPath string, outputFullPath string, lineComment []byte, blockCommentStart []byte, blockCommentEnd []byte) *Parser {
	p := Parser{
		outBuffer:  NewFileWriter(),
		inFiles:    make([]*os.File, 0, 1),
		blocks:     make([]FileBlock, 0, 1),
		blockStack: make([]FileBlockReader, 0, 1),
		queue:      make([]byte, 0, 1),
	}
	p.StartNew(varmap, opFile, opFileCol, opFileRow, inputFullPath, outputDirPath, outputFullPath, lineComment, blockCommentStart, blockCommentEnd)
	return &p
}

func (p *Parser) StartNew(varmap *VarMap, opFile string, opFileCol uint32, opFileRow uint32, inputFullPath string, outputDirPath string, outputFullPath string, lineComment []byte, blockCommentStart []byte, blockCommentEnd []byte) {
	if p.state != PZ_INVALID {
		p.Close()
	}
	err := os.MkdirAll(outputDirPath, os.ModeDir|os.ModePerm)
	if err != nil {
		LogFatal(OP_CREATE_OUTPUT_DIRECTORIES, opFile, opFileCol, opFileRow, "failed to create output directories '%s': %s", outputDirPath, err)
	}
	outFile, err := os.OpenFile(outputFullPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, os.ModePerm)
	if err != nil {
		LogFatal(OP_CREATE_OUTPUT_FILE, opFile, opFileCol, opFileRow, "failed to create output file '%s': %s", outputFullPath, err)
	}
	inFile, err := os.OpenFile(inputFullPath, os.O_RDONLY, 0)
	if err != nil {
		LogFatal(OP_OPEN_INPUT_FILE, opFile, opFileCol, opFileRow, "failed to open input file '%s': %s", inputFullPath, err)
		outFile.Close()
	}
	inStat, err := inFile.Stat()
	if err != nil {
		LogFatal(OP_OPEN_INPUT_FILE, opFile, opFileCol, opFileRow, "failed to get input file '%s' size: %s", inputFullPath, err)
		outFile.Close()
		inFile.Close()
	}
	p.opFile = opFile
	p.opFileRow = opFileRow
	p.opFileCol = opFileCol
	p.outFile = outFile
	p.outBuffer.StartNewFile(outFile)
	p.varmap = varmap
	p.inFiles = append(p.inFiles, inFile)
	p.blocks = append(p.blocks, FileBlock{
		fileidx: 0,
		start:   0,
		end:     inStat.Size(),
		col:     1,
		row:     1,
	})
	p.blockStack = append(p.blockStack, FileBlockReader{
		block:     p.blocks[0],
		pos:       0,
		last_byte: 0,
	})
	p.queue = make([]byte, 0, 1)
	p.lineComment = lineComment
	p.blockCommentStart = blockCommentStart
	p.blockCommentEnd = blockCommentEnd
	p.commentMatchPos = 0
	p.last_byte = 0
	p.state = PZ_SOURCE_NORMAL
}

func (p *Parser) Close() {
	err := p.outBuffer.Flush()
	if err != nil {
		LogError(OP_CLOSE_OUTPUT_FILE, p.opFile, p.opFileCol, p.opFileRow, "error when writing final data to output file '%s': %s", p.outFile.Name(), err)
	}
	for _, file := range p.inFiles {
		file.Close()
	}
	p.outFile.Close()
	p.opFile = ""
	p.opFileRow = 0
	p.opFileCol = 0
	p.outFile = nil
	p.outBuffer = nil
	p.varmap = nil
	p.inFiles = p.inFiles[:0]
	p.blocks = p.blocks[:0]
	p.blockStack = p.blockStack[:0]
	p.queue = p.queue[:0]
	p.state = PZ_INVALID
}

func (p *Parser) LoadByte() bool {
	b, last, ok := p.PeekByte()
	if ok {
		last.last_byte = b
		last.pos += 1
		p.last_byte = b
	}
	return ok
}

func (p *Parser) CommitByte(b byte, last *FileBlockReader, ok bool) bool {
	b, last, ok := p.PeekByte()
	if ok {
		last.last_byte = b
		last.pos += 1
		p.last_byte = b
	}
	return ok
}

func (p *Parser) PeekByte() (b byte, last *FileBlockReader, ok bool) {
	var lastBlock *FileBlockReader
	var lastBlockIdx int
	for {
		if len(p.blockStack) == 0 {
			return 0, nil, false
		}
		lastBlockIdx = len(p.blockStack) - 1
		lastBlock = &p.blockStack[lastBlockIdx]
		if lastBlock.pos < lastBlock.block.end {
			break
		}
		p.blockStack = p.blockStack[:lastBlockIdx]
	}
	if ByteIsEndOfLine(lastBlock.last_byte) {
		lastBlock.block.col = 1
		lastBlock.block.row += 1
	}
	var bb [1]byte
	n, err := p.inFiles[lastBlock.block.fileidx].ReadAt(bb[:], lastBlock.pos)
	if err != nil {
		f, r, c := p.GetCurrentFilePos()
		LogFatal(OP_READ_INPUT_BYTE, f, c, r, "failed to read input byte")
	}
	return bb[0], lastBlock, n == 1
}

func (p *Parser) Parse() {
	defer p.Close()
NEW_STATE:
	switch p.state {
	case PZ_SOURCE_NORMAL:
		for p.LoadByte() {
			if len(p.lineComment) > 0 && p.lineComment[0] == p.last_byte {
				p.outBuffer.Flush()
				p.outBuffer.SetCanFlush(false)
				p.state = PZ_SOURCE_NORMAL_POSSIBLE_COMMENT
				p.commentMatchPos = 1
				p.matchingLineComment = true
				if len(p.lineComment) == 1 {
					p.BufferLastByte()
					p.inBlockComment = false
					p.state = PZ_SOURCE_COMMENT_POSSIBLE_COMMAND
					goto NEW_STATE
				}
			}
			if len(p.blockCommentStart) > 0 && p.blockCommentStart[0] == p.last_byte {
				p.outBuffer.Flush()
				p.outBuffer.SetCanFlush(false)
				p.state = PZ_SOURCE_NORMAL_POSSIBLE_COMMENT
				p.commentMatchPos = 1
				p.matchingBlockComment = true
				if len(p.blockCommentStart) == 1 {
					p.BufferLastByte()
					p.inBlockComment = true
					p.state = PZ_SOURCE_COMMENT_POSSIBLE_COMMAND
					goto NEW_STATE
				}
			}
			p.BufferLastByte()
		}
	case PZ_SOURCE_NORMAL_POSSIBLE_COMMENT:
		for p.LoadAndBufferByte() {
			didMatch := false
			if p.matchingLineComment && len(p.lineComment) > int(p.commentMatchPos) && p.lineComment[p.commentMatchPos] == p.last_byte {
				didMatch = true
				if len(p.lineComment) == int(p.commentMatchPos+1) {
					p.state = PZ_SOURCE_COMMENT_POSSIBLE_COMMAND
					p.inBlockComment = false
					goto NEW_STATE
				}
			} else {
				p.matchingLineComment = false
			}
			if p.matchingBlockComment && len(p.blockCommentStart) > int(p.commentMatchPos) && p.blockCommentStart[p.commentMatchPos] == p.last_byte {
				didMatch = true
				if len(p.blockCommentStart) == int(p.commentMatchPos+1) {
					p.state = PZ_SOURCE_COMMENT_POSSIBLE_COMMAND
					p.inBlockComment = true
					goto NEW_STATE
				}
			} else {
				p.matchingBlockComment = false
			}
			if didMatch {
				p.commentMatchPos += 1
			}
		}
	case PZ_SOURCE_COMMENT_POSSIBLE_COMMAND:
		for p.LoadAndBufferByte() {
			if !ByteIsInlineSpace(p.last_byte) {
				if p.last_byte == CMD_START {
					p.state = PZ_TRIM_COMMAND_PREFIX
					goto NEW_STATE
				} else {
					p.state = PZ_SOURCE_COMMENT_NO_COMMAND
					p.outBuffer.SetCanFlush(true)
					if p.inBlockComment {
						if 
					} else {

					}
					goto NEW_STATE
				}
			}
		}
	case PZ_SOURCE_COMMENT_NO_COMMAND:
		for p.LoadAndBufferByte() {
			for patIdx, patDat := range p.validCommentCloses {
				if patDat[0] == p.last_byte {
					p.state = PZ_SOURCE_COMMENT_TERMINAL
					p.commentMatchIdx = patIdx
					p.commentMatchPos = 1
					if p.commentMatchPos == int64(len(patDat)) {
						p.state = PZ_SOURCE_NORMAL
					}
					goto NEW_STATE
				}
			}
		}
	case PZ_SOURCE_COMMENT_TERMINAL:
		for p.LoadAndBufferByte() {
			if p.validCommentCloses[p.commentMatchIdx][p.commentMatchPos] == p.last_byte {
				p.commentMatchPos += 1
				if p.commentMatchPos == int64(len(p.commentPatterns[p.commentMatchIdx][0])) {
					p.state = PZ_SOURCE_NORMAL
					p.outBuffer.SetCanFlush(true)
					goto NEW_STATE
				}
			} else {
				for patIdx, patDat := range p.validCommentCloses[p.commentMatchIdx:] {
					if bytes.Equal(patDat[:p.outBuffer.BufferedLen()], p.outBuffer.BufferedBytes()) {
						p.commentMatchIdx += patIdx
						p.commentMatchPos += 1
						if p.commentMatchPos == int64(len(patDat)) {
							p.state = PZ_SOURCE_NORMAL
							p.outBuffer.SetCanFlush(true)
							goto NEW_STATE
						}
					}
				}
			}
		}
	case PZ_TRIM_COMMAND_PREFIX:
		p.outBuffer.TruncateBuffer()
		p.outBuffer.SetCanFlush(true)
		p.state = PZ_COMMAND
		goto NEW_STATE
	case PZ_COMMAND:
	default:
		f, r, c := p.GetCurrentFilePos()
		LogFatal(OP_UNKNOWN, f, c, r, "parser in invalid state")
	}
}

func (p *Parser) GetCurrentFilePos() (file string, row uint32, col uint32) {
	bidx := len(p.blockStack) - 1
	b := p.blockStack[bidx]
	file = p.inFiles[b.block.fileidx].Name()
	row = b.block.row
	col = b.block.col
	return
}

func (p *Parser) LoadAndBufferByte() bool {
	result := p.LoadByte()
	if result {
		p.BufferLastByte()
	}
	return result
}

func (p *Parser) BufferLastByte() {
	err := p.outBuffer.WriteByte(p.last_byte)
	if err != nil {
		f, r, c := p.GetCurrentFilePos()
		LogFatal(OP_WRITE_OUTPUT_BYTE, f, c, r, "failed to write byte to output file: %s", err)
	}
}

func (p *Parser) ConsumeUntilByte(possible ...byte) {
	b, last, ok := p.PeekByte()
	
}