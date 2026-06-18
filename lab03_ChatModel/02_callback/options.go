package main

import (
	"reflect"
	"time"
	"unsafe"

	"github.com/cloudwego/eino/components/model"
)

type MyChatModelOptions struct {
	Options    *model.Options
	RetryCount int
	Timeout    time.Duration
}

func WithRetryCount(count int) model.Option {
	return model.WrapImplSpecificOptFn(func(o *MyChatModelOptions) {
		o.RetryCount = count
	})
}

func WithTimeout(timeout time.Duration) model.Option {
	return model.WrapImplSpecificOptFn(func(o *MyChatModelOptions) {
		o.Timeout = timeout
	})
}

func applyMyOptions(implOpts *MyChatModelOptions, opts ...model.Option) error {
	if implOpts == nil {
		return errNilImplOpts
	}
	if implOpts.Options == nil {
		implOpts.Options = &model.Options{}
	}

	for _, opt := range opts {
		if applyFn := getApplyFn(opt); applyFn != nil {
			applyFn(implOpts.Options)
		}
		if implFn := getImplSpecificFn(opt); implFn != nil {
			implFn(implOpts)
		}
	}
	return nil
}

func getApplyFn(opt model.Option) func(*model.Options) {
	v := reflect.ValueOf(opt)
	f := v.FieldByName("apply")
	if !f.IsValid() || f.IsZero() {
		return nil
	}
	if !f.CanInterface() {
		f = reflect.NewAt(f.Type(), unsafePointer(f)).Elem()
	}
	fn, ok := f.Interface().(func(*model.Options))
	if !ok {
		return nil
	}
	return fn
}

func getImplSpecificFn(opt model.Option) func(*MyChatModelOptions) {
	v := reflect.ValueOf(opt)
	f := v.FieldByName("implSpecificOptFn")
	if !f.IsValid() || f.IsZero() {
		return nil
	}
	if !f.CanInterface() {
		f = reflect.NewAt(f.Type(), unsafePointer(f)).Elem()
	}
	fn, ok := f.Interface().(func(*MyChatModelOptions))
	if !ok {
		return nil
	}
	return fn
}

func unsafePointer(v reflect.Value) unsafe.Pointer {
	return unsafe.Pointer(v.UnsafeAddr())
}
