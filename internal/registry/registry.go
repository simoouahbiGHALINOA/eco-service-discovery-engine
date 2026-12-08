package registry

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

var ErrInvalidRegistration = errors.New("service, address, and positive ttl are required")

type Endpoint struct {
	Address   string
	ExpiresAt time.Time
}

type Registry struct {
	mu       sync.Mutex
	services map[string]map[string]Endpoint
}

func New() *Registry {
	return &Registry{services: make(map[string]map[string]Endpoint)}
}

func (r *Registry) Register(service, address string, ttl time.Duration, now time.Time) error {
	if strings.TrimSpace(service) == "" || strings.TrimSpace(address) == "" || ttl <= 0 {
		return ErrInvalidRegistration
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.services[service] == nil {
		r.services[service] = make(map[string]Endpoint)
	}
	r.services[service][address] = Endpoint{Address: address, ExpiresAt: now.Add(ttl)}
	return nil
}

func (r *Registry) Resolve(service string, now time.Time) []Endpoint {
	r.mu.Lock()
	defer r.mu.Unlock()
	endpoints := r.services[service]
	active := make([]Endpoint, 0, len(endpoints))
	for address, endpoint := range endpoints {
		if !endpoint.ExpiresAt.After(now) {
			delete(endpoints, address)
			continue
		}
		active = append(active, endpoint)
	}
	sort.Slice(active, func(i, j int) bool { return active[i].Address < active[j].Address })
	return active
}
