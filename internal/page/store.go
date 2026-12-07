package page

import (
	"sort"
	"sync"

	networkingv1 "k8s.io/api/networking/v1"
)

// Service is one HTTPS name on a list tab.
type Service struct {
	Host string
	Hint string
}

type caState struct {
	bytes CABytes
	err   string
}

type caCard struct {
	ID      string
	Display string
	Ready   bool
	Error   string
}

type store struct {
	mu      sync.RWMutex
	cfg     Config
	cas     map[string]caState
	ingress map[string]*networkingv1.Ingress
}

func newStore(cfg Config) *store {
	cas := map[string]caState{}
	for _, ref := range cfg.CAs {
		cas[ref.ID] = caState{err: "waiting for certificate secret"}
	}
	return &store{
		cfg:     cfg,
		cas:     cas,
		ingress: map[string]*networkingv1.Ingress{},
	}
}

func (s *store) setCA(id string, ca CABytes, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.cas[id] = caState{err: err.Error()}
		return
	}
	s.cas[id] = caState{bytes: ca}
}

func (s *store) upsertIngress(ing *networkingv1.Ingress) {
	if ing == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := ing.Namespace + "/" + ing.Name
	s.ingress[key] = ing.DeepCopy()
}

func (s *store) deleteIngress(ns, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.ingress, ns+"/"+name)
}

func (s *store) listServices(f Filter, skipHost string) []Service {
	s.mu.RLock()
	defer s.mu.RUnlock()
	byHost := map[string]Service{}
	for _, ing := range s.ingress {
		hint := Hint(ing)
		for _, h := range f.Hosts(ing) {
			if skipHost != "" && h == skipHost {
				continue
			}
			byHost[h] = Service{Host: h, Hint: hint}
		}
	}
	list := make([]Service, 0, len(byHost))
	for _, svc := range byHost {
		list = append(list, svc)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Host < list[j].Host })
	return list
}

func (s *store) caCards() []caCard {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]caCard, 0, len(s.cfg.CAs))
	for _, ref := range s.cfg.CAs {
		st := s.cas[ref.ID]
		out = append(out, caCard{
			ID:      ref.ID,
			Display: ref.Display,
			Ready:   len(st.bytes.PEM) > 0,
			Error:   st.err,
		})
	}
	return out
}

func (s *store) caByID(id string) (CABytes, string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.cas[id]
	if !ok {
		return CABytes{}, "unknown certificate", false
	}
	if len(st.bytes.PEM) == 0 {
		err := st.err
		if err == "" {
			err = "certificate not available"
		}
		return CABytes{}, err, true
	}
	return st.bytes, "", true
}
