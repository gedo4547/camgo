package io

type Writer interface {
	Write(o any) bool
}
