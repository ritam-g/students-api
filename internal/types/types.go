package types

type Stuendt struct{
	Id int64 // this id will store in db right so we the tipe of int64 
	Email string `validate:"required"`
	Name string `validate:"required"`
	Age int `validate:"required"`
}