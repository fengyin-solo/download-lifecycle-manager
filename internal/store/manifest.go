package store
import("sync";"dloader/internal/model")
type ManifestStore struct{mu sync.Mutex;items map[string]*model.Manifest}
func NewManifestStore()*ManifestStore{return &ManifestStore{items:map[string]*model.Manifest{}}}
func(s *ManifestStore)Save(m *model.Manifest){s.mu.Lock();defer s.mu.Unlock();s.items[m.ID]=m.Clone()}
func(s *ManifestStore)Get(id string)*model.Manifest{s.mu.Lock();defer s.mu.Unlock();m:=s.items[id];return m.Clone()}

