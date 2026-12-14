package iface

import (
	"reflect"
)

func IsNil(i any) bool {
	if i == nil {
		return true
	}

	val := reflect.ValueOf(i)
	switch val.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.UnsafePointer, reflect.Interface, reflect.Slice:
		return val.IsNil()
	}
	return false
}
