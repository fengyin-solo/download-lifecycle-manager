package model
type Transfer struct{ID,State string;Bytes int64;Retry int}
func(t *Transfer)Clone()*Transfer{if t==nil{return nil};cp:=*t;return &cp}

