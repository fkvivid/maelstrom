package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	flvtag "github.com/yutopp/go-flv/tag"
	"github.com/yutopp/go-rtmp"
	rtmpmsg "github.com/yutopp/go-rtmp/message"
)

var relay = newRelayService()

type handler struct {
	rtmp.DefaultHandler
	cfg       config
	conn      *rtmp.Conn
	streamKey string
	sourceURL string
	pub       *pub
	sub       *sub
}

func (h *handler) OnServe(conn *rtmp.Conn) {
	h.conn = conn
}

func (h *handler) OnPublish(_ *rtmp.StreamContext, _ uint32, cmd *rtmpmsg.NetStreamPublish) error {
	if cmd.PublishingName != h.cfg.StreamKey {
		return errors.New("invalid stream key")
	}
	if h.sub != nil {
		return errors.New("cannot publish on a play connection")
	}

	ps, err := relay.newPubsub(cmd.PublishingName)
	if err != nil {
		return err
	}

	pub := &pub{ps: ps}
	ps.setPub(pub)
	h.pub = pub
	h.streamKey = cmd.PublishingName
	h.sourceURL = "rtmp://" + h.cfg.RTMPHost + "/live/" + h.streamKey

	log.Printf("publish started: %s", h.streamKey)
	go notifyTranscodeStart(h.cfg.TranscodeURL, h.streamKey, h.sourceURL)
	return nil
}

func (h *handler) OnPlay(ctx *rtmp.StreamContext, _ uint32, cmd *rtmpmsg.NetStreamPlay) error {
	if h.pub != nil {
		return errors.New("cannot play on a publish connection")
	}

	ps, err := relay.getPubsub(cmd.StreamName)
	if err != nil {
		return err
	}

	s := ps.subscribe()
	s.eventCallback = playEventCallback(h.conn, ctx.StreamID)
	h.sub = s

	log.Printf("play started: %s", cmd.StreamName)
	return nil
}

func (h *handler) OnSetDataFrame(timestamp uint32, data *rtmpmsg.NetStreamSetDataFrame) error {
	if h.pub == nil {
		return nil
	}

	r := bytes.NewReader(data.Payload)
	var script flvtag.ScriptData
	if err := flvtag.DecodeScriptData(r, &script); err != nil {
		return nil
	}

	return h.pub.publish(&flvtag.FlvTag{
		TagType:   flvtag.TagTypeScriptData,
		Timestamp: timestamp,
		Data:      &script,
	})
}

func (h *handler) OnAudio(timestamp uint32, payload io.Reader) error {
	if h.pub == nil {
		return nil
	}

	var audio flvtag.AudioData
	if err := flvtag.DecodeAudioData(payload, &audio); err != nil {
		return err
	}

	body := new(bytes.Buffer)
	if _, err := io.Copy(body, audio.Data); err != nil {
		return err
	}
	audio.Data = body

	return h.pub.publish(&flvtag.FlvTag{
		TagType:   flvtag.TagTypeAudio,
		Timestamp: timestamp,
		Data:      &audio,
	})
}

func (h *handler) OnVideo(timestamp uint32, payload io.Reader) error {
	if h.pub == nil {
		return nil
	}

	var video flvtag.VideoData
	if err := flvtag.DecodeVideoData(payload, &video); err != nil {
		return err
	}

	body := new(bytes.Buffer)
	if _, err := io.Copy(body, video.Data); err != nil {
		return err
	}
	video.Data = body

	return h.pub.publish(&flvtag.FlvTag{
		TagType:   flvtag.TagTypeVideo,
		Timestamp: timestamp,
		Data:      &video,
	})
}

func (h *handler) OnDeleteStream(_ uint32, _ *rtmpmsg.NetStreamDeleteStream) error {
	h.notifyStop()
	return nil
}

func (h *handler) OnClose() {
	h.notifyStop()
}

func (h *handler) notifyStop() {
	if h.pub != nil {
		_ = h.pub.close()
		h.pub = nil
	}
	if h.sub != nil {
		_ = h.sub.close()
		h.sub = nil
	}
	if h.streamKey == "" {
		return
	}

	log.Printf("publish ended: %s", h.streamKey)
	_ = notifyTranscodeStop(h.cfg.TranscodeURL, h.streamKey)
	h.streamKey = ""
}

func notifyTranscodeStart(baseURL, streamKey, sourceURL string) {
	body, _ := json.Marshal(map[string]string{
		"stream_key": streamKey,
		"source_url": sourceURL,
	})
	postJSON(baseURL+"/streams/start", body)
}

func notifyTranscodeStop(baseURL, streamKey string) error {
	body, _ := json.Marshal(map[string]string{"stream_key": streamKey})
	return postJSON(baseURL+"/streams/stop", body)
}

func postJSON(url string, body []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		log.Printf("transcode notify error: %v", err)
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("transcode notify failed: %v", err)
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode >= 300 {
		log.Printf("transcode notify bad status: %s", resp.Status)
	}
	return nil
}
