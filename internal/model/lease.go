package model
type Lease struct{ID string;Owner string;Epoch int}
func(l *Lease)Clone()*Lease{if l==nil{return nil};cp:=*l;return &cp}

