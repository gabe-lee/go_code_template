package main

import (
	"log"
	"unsafe"
)

var byte_to_hex = [512]byte{
	//       |         |         |         |         |         |         |         |         |         |         |         |         |         |         |         |
	'0', '0', '0', '1', '0', '2', '0', '3', '0', '4', '0', '5', '0', '6', '0', '7', '0', '8', '0', '9', '0', 'A', '0', 'B', '0', 'C', '0', 'D', '0', 'E', '0', 'F', //0
	'1', '0', '1', '1', '1', '2', '1', '3', '1', '4', '1', '5', '1', '6', '1', '7', '1', '8', '1', '9', '1', 'A', '1', 'B', '1', 'C', '1', 'D', '1', 'E', '1', 'F', //1
	'2', '0', '2', '1', '2', '2', '2', '3', '2', '4', '2', '5', '2', '6', '2', '7', '2', '8', '2', '9', '2', 'A', '2', 'B', '2', 'C', '2', 'D', '2', 'E', '2', 'F', //2
	'3', '0', '3', '1', '3', '2', '3', '3', '3', '4', '3', '5', '3', '6', '3', '7', '3', '8', '3', '9', '3', 'A', '3', 'B', '3', 'C', '3', 'D', '3', 'E', '3', 'F', //3
	'4', '0', '4', '1', '4', '2', '4', '3', '4', '4', '4', '5', '4', '6', '4', '7', '4', '8', '4', '9', '4', 'A', '4', 'B', '4', 'C', '4', 'D', '4', 'E', '4', 'F', //4
	'5', '0', '5', '1', '5', '2', '5', '3', '5', '4', '5', '5', '5', '6', '5', '7', '5', '8', '5', '9', '5', 'A', '5', 'B', '5', 'C', '5', 'D', '5', 'E', '5', 'F', //5
	'6', '0', '6', '1', '6', '2', '6', '3', '6', '4', '6', '5', '6', '6', '6', '7', '6', '8', '6', '9', '6', 'A', '6', 'B', '6', 'C', '6', 'D', '6', 'E', '6', 'F', //6
	'7', '0', '7', '1', '7', '2', '7', '3', '7', '4', '7', '5', '7', '6', '7', '7', '7', '8', '7', '9', '7', 'A', '7', 'B', '7', 'C', '7', 'D', '7', 'E', '7', 'F', //7
	'8', '0', '8', '1', '8', '2', '8', '3', '8', '4', '8', '5', '8', '6', '8', '7', '8', '8', '8', '9', '8', 'A', '8', 'B', '8', 'C', '8', 'D', '8', 'E', '8', 'F', //8
	'9', '0', '9', '1', '9', '2', '9', '3', '9', '4', '9', '5', '9', '6', '9', '7', '9', '8', '9', '9', '9', 'A', '9', 'B', '9', 'C', '9', 'D', '9', 'E', '9', 'F', //9
	'A', '0', 'A', '1', 'A', '2', 'A', '3', 'A', '4', 'A', '5', 'A', '6', 'A', '7', 'A', '8', 'A', '9', 'A', 'A', 'A', 'B', 'A', 'C', 'A', 'D', 'A', 'E', 'A', 'F', //A
	'B', '0', 'B', '1', 'B', '2', 'B', '3', 'B', '4', 'B', '5', 'B', '6', 'B', '7', 'B', '8', 'B', '9', 'B', 'A', 'B', 'B', 'B', 'C', 'B', 'D', 'B', 'E', 'B', 'F', //B
	'C', '0', 'C', '1', 'C', '2', 'C', '3', 'C', '4', 'C', '5', 'C', '6', 'C', '7', 'C', '8', 'C', '9', 'C', 'A', 'C', 'B', 'C', 'C', 'C', 'D', 'C', 'E', 'C', 'F', //C
	'D', '0', 'D', '1', 'D', '2', 'D', '3', 'D', '4', 'D', '5', 'D', '6', 'D', '7', 'D', '8', 'D', '9', 'D', 'A', 'D', 'B', 'D', 'C', 'D', 'D', 'D', 'E', 'D', 'F', //D
	'E', '0', 'E', '1', 'E', '2', 'E', '3', 'E', '4', 'E', '5', 'E', '6', 'E', '7', 'E', '8', 'E', '9', 'E', 'A', 'E', 'B', 'E', 'C', 'E', 'D', 'E', 'E', 'E', 'F', //E
	'F', '0', 'F', '1', 'F', '2', 'F', '3', 'F', '4', 'F', '5', 'F', '6', 'F', '7', 'F', '8', 'F', '9', 'F', 'A', 'F', 'B', 'F', 'C', 'F', 'D', 'F', 'E', 'F', 'F', //F
}

func depth_suffix(depth uint64) string {
	var bstr [17]byte
	bstr[0] = '_'
	var l int = 1
	var ll int = 1
	for depth > 0 {
		b := byte(depth & 0xFF)
		depth >>= 8
		bb := int(b) * 2
		bstr[ll] = byte_to_hex[bb]
		bstr[ll+1] = byte_to_hex[bb+1]
		l += 1
		ll += 2
	}
	l = min(l, 2)
	return string(bstr[:])
}

func LogWarn(op string, file string, col uint32, row uint32, fmt string, args ...any) {
	fullArgs := make([]any, 0, len(args)+3)
	fullArgs = append(fullArgs, any(op), any(file), any(row), any(col))
	fullArgs = append(fullArgs, args...)
	log.Printf("\x1b[0;33mWARNING: %s : %s:%d:%d => "+fmt+"\x1b[0m\n", fullArgs...)
}
func LogError(op string, file string, col uint32, row uint32, fmt string, args ...any) {
	fullArgs := make([]any, 0, len(args)+3)
	fullArgs = append(fullArgs, any(op), any(file), any(row), any(col))
	fullArgs = append(fullArgs, args...)
	log.Printf("\x1b[0;31mERROR: %s : %s:%d:%d => "+fmt+"\x1b[0m\n", fullArgs...)
}
func LogFatal(op string, file string, col uint32, row uint32, fmt string, args ...any) {
	fullArgs := make([]any, 0, len(args)+3)
	fullArgs = append(fullArgs, any(op), any(file), any(row), any(col))
	fullArgs = append(fullArgs, args...)
	log.Printf("\x1b[1;91mFATAL: %s : %s:%d:%d => "+fmt+"\x1b[0m\n", fullArgs...)
	panic(struct{}{})
}

func ByteIsEndOfLine(b byte) bool {
	switch b {
	case '\n', '\v', '\f':
		return true
	default:
		return false
	}
}
func ByteIsSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\v', '\f', '\r':
		return true
	default:
		return false
	}
}
func ByteIsInlineSpace(b byte) bool {
	switch b {
	case ' ', '\t':
		return true
	default:
		return false
	}
}

func Bool2Num[T ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr | ~int | ~int8 | ~int16 | ~int32 | ~int64](val bool) T {
	return *(*T)(unsafe.Pointer(&val))
}
func Bools2Flags[T ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr](flags ...bool) T {
	var out T
	for i, f := range flags {
		out |= (*(*T)(unsafe.Pointer(&f))) << i
	}
	return out
}
