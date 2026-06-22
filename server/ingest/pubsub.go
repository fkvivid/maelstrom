package main

import (
	"bytes"
	"sync"

	flvtag "github.com/yutopp/go-flv/tag"
)

type pubsub struct {
	srv  *relayService
	name string

	pub  *pub
	subs []*sub

	mu sync.Mutex
}

func newPubsub(srv *relayService, name string) *pubsub {
	return &pubsub{
		srv:  srv,
		name: name,
		subs: make([]*sub, 0),
	}
}

func (ps *pubsub) deregister() error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	for _, s := range ps.subs {
		_ = s.close()
	}
	return ps.srv.removePubsub(ps.name)
}

func (ps *pubsub) setPub(pub *pub) {
	ps.pub = pub
}

func (ps *pubsub) subscribe() *sub {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	s := &sub{}
	ps.subs = append(ps.subs, s)
	return s
}

type pub struct {
	ps *pubsub

	avcSeqHeader *flvtag.FlvTag
	lastKeyFrame *flvtag.FlvTag
}

func (p *pub) publish(flv *flvtag.FlvTag) error {
	switch flv.Data.(type) {
	case *flvtag.AudioData, *flvtag.ScriptData:
		for _, s := range p.ps.subs {
			_ = s.onEvent(cloneFLVTag(flv))
		}

	case *flvtag.VideoData:
		d := flv.Data.(*flvtag.VideoData)
		if d.AVCPacketType == flvtag.AVCPacketTypeSequenceHeader {
			p.avcSeqHeader = flv
		}
		if d.FrameType == flvtag.FrameTypeKeyFrame {
			p.lastKeyFrame = flv
		}

		for _, s := range p.ps.subs {
			if !s.initialized {
				if p.avcSeqHeader != nil {
					_ = s.onEvent(cloneFLVTag(p.avcSeqHeader))
				}
				if p.lastKeyFrame != nil {
					_ = s.onEvent(cloneFLVTag(p.lastKeyFrame))
				}
				s.initialized = true
				continue
			}
			_ = s.onEvent(cloneFLVTag(flv))
		}
	}

	return nil
}

func (p *pub) close() error {
	return p.ps.deregister()
}

type sub struct {
	initialized   bool
	closed          bool
	lastTimestamp   uint32
	eventCallback   func(*flvtag.FlvTag) error
}

func (s *sub) onEvent(flv *flvtag.FlvTag) error {
	if s.closed {
		return nil
	}

	if flv.Timestamp != 0 && s.lastTimestamp == 0 {
		s.lastTimestamp = flv.Timestamp
	}
	flv.Timestamp -= s.lastTimestamp

	return s.eventCallback(flv)
}

func (s *sub) close() error {
	if s.closed {
		return nil
	}
	s.closed = true
	return nil
}

func cloneFLVTag(flv *flvtag.FlvTag) *flvtag.FlvTag {
	v := *flv

	switch data := flv.Data.(type) {
	case *flvtag.AudioData:
		cloned := *data
		cloned.Data = bytes.NewBuffer(data.Data.(*bytes.Buffer).Bytes())
		v.Data = &cloned
	case *flvtag.VideoData:
		cloned := *data
		cloned.Data = bytes.NewBuffer(data.Data.(*bytes.Buffer).Bytes())
		v.Data = &cloned
	case *flvtag.ScriptData:
		cloned := *data
		v.Data = &cloned
	}

	return &v
}
