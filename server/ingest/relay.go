package main

import (
	"fmt"
	"sync"
)

type relayService struct {
	streams map[string]*pubsub
	mu      sync.Mutex
}

func newRelayService() *relayService {
	return &relayService{
		streams: make(map[string]*pubsub),
	}
}

func (s *relayService) newPubsub(key string) (*pubsub, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.streams[key]; ok {
		return nil, fmt.Errorf("already published: %s", key)
	}

	ps := newPubsub(s, key)
	s.streams[key] = ps
	return ps, nil
}

func (s *relayService) getPubsub(key string) (*pubsub, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ps, ok := s.streams[key]
	if !ok {
		return nil, fmt.Errorf("not published: %s", key)
	}
	return ps, nil
}

func (s *relayService) removePubsub(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.streams[key]; !ok {
		return fmt.Errorf("not published: %s", key)
	}
	delete(s.streams, key)
	return nil
}
