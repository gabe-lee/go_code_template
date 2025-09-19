package main

type TokenKind uint8

const (
	TK_INVALID TokenKind = iota
	TK_RAW_SOURCE
)

type Token struct {
	data []byte
	kind TokenKind
}
