package model
type Transfer struct{ID,State string;Bytes int64;Retry int}
func(t *Transfer)Valid()bool{return t!=nil&&t.ID!=""&&t.Bytes>=0&&t.Retry>=0}
func(t *Transfer)CanRetry()bool{
 if t==nil{return false}
 return t.State=="failed"
}
func(t *Transfer)QueueRetry()bool{
 if !t.CanRetry(){return false}
 t.Retry++
 t.State="queued"
 return true
}
func(t *Transfer)Clone()*Transfer{if t==nil{return nil};cp:=*t;return &cp}
