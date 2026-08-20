package model

type ContextJob struct { ID string; Attempts int; State string }
func (j *ContextJob) Clone()*ContextJob{ if j==nil{return nil}; cp:=*j; return &cp }

