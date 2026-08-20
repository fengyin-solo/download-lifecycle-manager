package model
type RequestScope struct{Tenant string;RequestID string;Labels []string}
func(s *RequestScope)Reset(){s.Tenant="";s.RequestID="";s.Labels=s.Labels[:0]}

