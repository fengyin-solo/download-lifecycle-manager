package model
type Manifest struct{ID string;Parts []string}
func(m *Manifest)Clone()*Manifest{if m==nil{return nil};return &Manifest{ID:m.ID,Parts:append([]string(nil),m.Parts...)}}

