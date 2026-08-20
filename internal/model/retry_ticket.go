package model
type RetryTicket struct{ID string;Status string;Count int;LastError string}
func(t *RetryTicket)Clone()*RetryTicket{if t==nil{return nil};cp:=*t;return &cp}

