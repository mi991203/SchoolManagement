package model

type Student struct {
	Base
	SchoolID  uint64
	ClassID   uint64
	Name      string
	StudentNo string
}
