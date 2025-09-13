package main

import (
	"unsafe"
)

type VarMap struct {
	vals   map[string]Value
	strs   []string
	lists  [][]uint64
	locals map[string]uint64
}

func (vmap *VarMap) SetBool(name string, val bool) {
	var vv uint64
	if val {
		vv = 1
	}
	vmap.vals[name] = Value{
		val:      vv,
		val_type: T_BOOL,
	}
}
func (vmap *VarMap) SetRune(name string, val uint64) {
	vmap.vals[name] = Value{
		val:      val,
		val_type: T_CHAR,
	}
}
func (vmap *VarMap) SetUint(name string, val uint64) {
	vmap.vals[name] = Value{
		val:      val,
		val_type: T_UINT,
	}
}
func (vmap *VarMap) SetInt(name string, val int64) {
	vmap.vals[name] = Value{
		val:      *(*uint64)(unsafe.Pointer(&val)),
		val_type: T_INT,
	}
}
func (vmap *VarMap) SetFloat(name string, val float64) {
	vmap.vals[name] = Value{
		val:      *(*uint64)(unsafe.Pointer(&val)),
		val_type: T_FLOAT,
	}
}
func (vmap *VarMap) SetString(name string, val string) {
	stridx := uint64(len(vmap.strs))
	vmap.strs = append(vmap.strs, val)
	vmap.vals[name] = Value{
		val:      stridx,
		val_type: T_STRING,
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
		val:        listidx,
		val_type:   T_LIST,
		child_type: T_BOOL,
	}
}
func (vmap *VarMap) SetUintList(name string, vals []uint64) {
	listidx := uint64(len(vmap.lists))
	vmap.lists = append(vmap.lists, vals)
	vmap.vals[name] = Value{
		val:        listidx,
		val_type:   T_LIST,
		child_type: T_UINT,
	}
}
func (vmap *VarMap) SetRuneList(name string, vals []uint64) {
	listidx := uint64(len(vmap.lists))
	vmap.lists = append(vmap.lists, vals)
	vmap.vals[name] = Value{
		val:        listidx,
		val_type:   T_LIST,
		child_type: T_CHAR,
	}
}
func (vmap *VarMap) SetIntList(name string, vals []int64) {
	list := *(*[]uint64)(unsafe.Pointer(&vals))
	listidx := uint64(len(vmap.lists))
	vmap.lists = append(vmap.lists, list)
	vmap.vals[name] = Value{
		val:        listidx,
		val_type:   T_LIST,
		child_type: T_INT,
	}
}
func (vmap *VarMap) SetFloatList(name string, vals []float64) {
	list := *(*[]uint64)(unsafe.Pointer(&vals))
	listidx := uint64(len(vmap.lists))
	vmap.lists = append(vmap.lists, list)
	vmap.vals[name] = Value{
		val:        listidx,
		val_type:   T_LIST,
		child_type: T_FLOAT,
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
		val:        listidx,
		val_type:   T_LIST,
		child_type: T_STRING,
	}
}

func (vmap *VarMap) SetLocalBool(name string, val bool, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetBool(lname, val)
	return
}
func (vmap *VarMap) SetLocalUint(name string, val uint64, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetUint(lname, val)
	return
}
func (vmap *VarMap) SetLocalInt(name string, val int64, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetInt(lname, val)
	return
}
func (vmap *VarMap) SetLocalRune(name string, val uint64, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetRune(lname, val)
	return
}
func (vmap *VarMap) SetLocalFloat(name string, val float64, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetFloat(lname, val)
	return
}
func (vmap *VarMap) SetLocalString(name string, val string, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetString(lname, val)
	return
}

func (vmap *VarMap) SetLocalBoolList(name string, val []bool, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetBoolList(lname, val)
	return
}
func (vmap *VarMap) SetLocalUintList(name string, val []uint64, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetUintList(lname, val)
	return
}
func (vmap *VarMap) SetLocalIntList(name string, val []int64, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetIntList(lname, val)
	return
}
func (vmap *VarMap) SetLocalRuneList(name string, val []uint64, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetRuneList(lname, val)
	return
}
func (vmap *VarMap) SetLocalFloatList(name string, val []float64, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetFloatList(lname, val)
	return
}
func (vmap *VarMap) SetLocalStringList(name string, val []string, depth uint64) (lname string) {
	suffix := depth_suffix(depth)
	lname = name + suffix
	vmap.SetStringList(lname, val)
	return
}

func (vmap *VarMap) GetGlobal(name string) (val Value, ok bool) {
	val, ok = vmap.vals[name]
	return
}
func (vmap *VarMap) GetLocal(name string, depth uint64) (val Value, ok bool) {
	suffix := depth_suffix(depth)
	lname := name + suffix
	val, ok = vmap.vals[lname]
	return
}

// type t interface {
// 	string | uint64 | int64 | bool | []string | []uint64 | []int64 | []bool
// }
