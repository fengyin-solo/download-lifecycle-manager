package service
import("strings";"dloader/internal/model";"dloader/internal/store")
type ManifestService struct{db *store.ManifestStore;scratch []string}
func NewManifestService(db *store.ManifestStore)*ManifestService{return &ManifestService{db:db,scratch:make([]string,0,8)}}
func(s *ManifestService)Upload(id,raw string){s.scratch=s.scratch[:0];for _,p:=range strings.Split(raw,","){s.scratch=append(s.scratch,strings.TrimSpace(p))}
	parts:=s.scratch
	
	s.db.Save(&model.Manifest{ID:id,Parts:parts})
}
func(s *ManifestService)Export(id string)[]string{m:=s.db.Get(id);if m==nil{return nil};return m.Parts}

