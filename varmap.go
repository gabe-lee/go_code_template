package main

import "unsafe"

type VarMap struct {
	vals  map[string]Value
	strs  []string
	lists [][]uint64
}

func (vmap *VarMap) SetBool(name string, val bool) {
	var vv uint64
	if val {
		vv = 1
	}
	vmap.vals[name] = Value{
		v:  vv,
		t:  TBool,
		tt: TNone,
	}
}
func (vmap *VarMap) SetUnsigned(name string, val uint64) {
	vmap.vals[name] = Value{
		v:  val,
		t:  TUnsigned,
		tt: TNone,
	}
}
func (vmap *VarMap) SetSigned(name string, val int64) {
	vmap.vals[name] = Value{
		v:  *(*uint64)(unsafe.Pointer(&val)),
		t:  TSigned,
		tt: TNone,
	}
}
func (vmap *VarMap) SetFloat(name string, val float64) {
	vmap.vals[name] = Value{
		v:  *(*uint64)(unsafe.Pointer(&val)),
		t:  TSigned,
		tt: TNone,
	}
}
func (vmap *VarMap) SetString(name string, val string) {
	stridx := uint64(len(vmap.strs))
	vmap.strs = append(vmap.strs, val)
	vmap.vals[name] = Value{
		v:  stridx,
		t:  TString,
		tt: TNone,
	}
}
func (vmap *VarMap) SetBoolList(name string, vals []bool) {
	list := make([]uint64, len(vals))
	for i := range vals {
		var vv uint64
		if vals[i] {
			vv = 1
		}
		list[i] = vv
	}
	listidx := uint64(len(vmap.lists))
	vmap.lists = append(vmap.lists, list)
	vmap.vals[name] = Value{
		v:  listidx,
		t:  TList,
		tt: TBool,
	}
}
func (vmap *VarMap) SetUnsignedList(name string, vals []uint64) {
	listidx := uint64(len(vmap.lists))
	vmap.lists = append(vmap.lists, vals)
	vmap.vals[name] = Value{
		v:  listidx,
		t:  TList,
		tt: TUnsigned,
	}
}
func (vmap *VarMap) SetSignedList(name string, vals []int64) {
	list := *(*[]uint64)(unsafe.Pointer(&vals))
	listidx := uint64(len(vmap.lists))
	vmap.lists = append(vmap.lists, list)
	vmap.vals[name] = Value{
		v:  listidx,
		t:  TList,
		tt: TBool,
	}
}
func (vmap *VarMap) SetFloatList(name string, vals []float64) {
	list := *(*[]uint64)(unsafe.Pointer(&vals))
	listidx := uint64(len(vmap.lists))
	vmap.lists = append(vmap.lists, list)
	vmap.vals[name] = Value{
		v:  listidx,
		t:  TList,
		tt: TBool,
	}
}
func (vmap *VarMap) SetStringList(name string, vals []string) {
	list := make([]uint64, len(vals))
	for i := range vals {
		stridx := uint64(len(vmap.strs))
		vmap.strs = append(vmap.strs, vals[i])
		list[i] = stridx
	}
	listidx := uint64(len(vmap.lists))
	vmap.lists = append(vmap.lists, list)
	vmap.vals[name] = Value{
		v:  listidx,
		t:  TList,
		tt: TString,
	}
}
func (vmap *VarMap) Get(name string) (val Value, ok bool) {
	val, ok = vmap.vals[name]
	return
}

// type t interface {
// 	string | uint64 | int64 | bool | []string | []uint64 | []int64 | []bool
// }

type Value struct {
	v  uint64
	t  Type
	tt Type
}

type Type uint8

const (
	TBool Type = iota
	TUnsigned
	TSigned
	TFloat
	TString
	TList
	TNone
	_TCount
)
