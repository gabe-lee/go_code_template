package main

import (
	"math"
	"unsafe"
)

const MAX_UINT_FOR_NEGATION uint64 = uint64(-math.MinInt64)

type Value struct {
	val         uint64
	len         uint32
	val_type    ValType
	child_type  ValType
	child_depth uint8
	source      ValSource
}

func (v Value) AsBool() bool {
	return v.val > 0
}
func (v Value) AsUint() uint64 {
	return v.val
}
func (v Value) AsChar() rune {
	return *(*rune)(unsafe.Pointer(&v.val))
}
func (v Value) AsInt() int64 {
	return *(*int64)(unsafe.Pointer(&v.val))
}
func (v Value) AsFloat() float64 {
	return *(*float64)(unsafe.Pointer(&v.val))
}
func (v Value) AsString(varmap *VarMap, excache []string, tempop string, file string, col uint32, row uint32) (str string, valid bool) {
	switch v.source {
	case VS_DIRECT:
		var vv [8]byte = *(*[8]byte)(unsafe.Pointer(&v.val))
		valid = true
		str = string(vv[:v.len])
		return
	case VS_EXPRCACHE:
		if v.val > uint64(len(excache)) {
			LogError(tempop, file, col, row, "string index %d out-of-bounds for expression string cache (len %d)", v.val, len(excache))
			return
		}
		str = excache[v.val]
		valid = true
	case VS_VARMAP:
		if v.val > uint64(len(varmap.strs)) {
			LogError(tempop, file, col, row, "string index %d out-of-bounds for global string cache (len %d)", v.val, len(varmap.strs))
			return
		}
		str = varmap.strs[v.val]
		valid = true
	default:
		LogFatal(tempop, file, col, row, "Value.source is invalid (%d)", v.source)
		return
	}
	return
}

func (v *Value) FromBool(val bool) {
	if val {
		v.val = 1
	} else {
		v.val = 0
	}
	v.val_type = T_BOOL
	v.child_type = T_INVALID
	v.child_depth = 0
	v.source = VS_DIRECT
}
func (v *Value) FromUint(val uint64) {
	v.val = val
	v.val_type = T_UINT
	v.child_type = T_INVALID
	v.child_depth = 0
	v.source = VS_DIRECT
}
func (v *Value) FromChar(val rune) {
	v.val = *(*uint64)(unsafe.Pointer(&val))
	v.val_type = T_CHAR
	v.child_type = T_INVALID
	v.child_depth = 0
	v.source = VS_DIRECT
}
func (v *Value) FromInt(val int64) {
	v.val = *(*uint64)(unsafe.Pointer(&val))
	v.val_type = T_INT
	v.child_type = T_INVALID
	v.child_depth = 0
	v.source = VS_DIRECT
}
func (v *Value) FromFloat(val float64) {
	v.val = *(*uint64)(unsafe.Pointer(&val))
	v.val_type = T_FLOAT
	v.child_type = T_INVALID
	v.child_depth = 0
	v.source = VS_DIRECT
}
func (v *Value) FromStringUseExCache(str string, excache *[]string) {
	if len(str) <= 8 {
		var b [8]byte
		v.len = uint32(copy(b[:], str))
		v.val = *(*uint64)(unsafe.Pointer(&b))
		v.val_type = T_STRING
		v.child_type = T_INVALID
		v.child_depth = 0
		v.source = VS_DIRECT
	} else {
		stridx := len(*excache)
		*excache = append(*excache, str)
		v.val = uint64(stridx)
		v.val_type = T_STRING
		v.child_type = T_INVALID
		v.child_depth = 0
		v.source = VS_EXPRCACHE
	}
}

// func (v *Value) FromStringUseGlobal(str string, varmap *VarMap) {
// 	if len(str) <= 8 {
// 		var b [8]byte
// 		v.len = uint32(copy(b[:], str))
// 		v.val = *(*uint64)(unsafe.Pointer(&b))
// 		v.val_type = T_STRING
// 		v.child_type = T_INVALID
// 		v.child_depth = 0
// 		v.source = VS_DIRECT
// 	} else {
// 		stridx := len(varmap.strs)
// 		varmap.strs = append(varmap.strs, str)
// 		v.val = uint64(stridx)
// 		v.val_type = T_STRING
// 		v.child_type = T_INVALID
// 		v.child_depth = 0
// 		v.source = VS_VARMAP
// 	}
// }

func StringFitsDirect(str string) bool {
	return len(str) <= 8
}

type ValSource uint8

const (
	VS_INVALID ValSource = iota
	VS_DIRECT
	VS_VARMAP
	VS_EXPRCACHE
)

type ValType uint8

const (
	T_INVALID ValType = iota
	T_BOOL
	T_UINT
	T_INT
	T_CHAR
	T_FLOAT
	T_STRING
	T_LIST
	T_BLOCK
)

var TYPE_NAME = [...]string{
	T_INVALID: "<invalid>",
	T_BOOL:    "bool",
	T_UINT:    "uint",
	T_INT:     "int",
	T_CHAR:    "char",
	T_FLOAT:   "float",
	T_STRING:  "string",
	T_LIST:    "list",
	T_BLOCK:   "block",
}
