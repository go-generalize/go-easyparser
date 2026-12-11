package main

type Embedded struct {
	Inner string `json:"same"`
	C     string `json:"embedded_c"`
}

type Other struct {
	X string
}

type Struct struct {
	Embedded
	Other `json:"other"`
	A     string `json:"-"`
	B     string `json:"-"`
	C     string `json:"same"`
	D     string `json:"d,omitempty"`
}
