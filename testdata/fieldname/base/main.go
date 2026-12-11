package main

type Embedded struct {
	Inner string `json:"same"`
}

type Struct struct {
	Embedded
	A string `json:"-"`
	B string `json:"-"`
	C string `json:"same"`
	D string `json:"d,omitempty"`
}
