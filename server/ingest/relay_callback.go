package main

import (
	"bytes"
	"context"

	flvtag "github.com/yutopp/go-flv/tag"
	"github.com/yutopp/go-rtmp"
	rtmpmsg "github.com/yutopp/go-rtmp/message"
)

func playEventCallback(conn *rtmp.Conn, streamID uint32) func(*flvtag.FlvTag) error {
	return func(flv *flvtag.FlvTag) error {
		buf := new(bytes.Buffer)

		switch d := flv.Data.(type) {
		case *flvtag.AudioData:
			if err := flvtag.EncodeAudioData(buf, d); err != nil {
				return err
			}
			return conn.Write(context.Background(), 5, flv.Timestamp, &rtmp.ChunkMessage{
				StreamID: streamID,
				Message:  &rtmpmsg.AudioMessage{Payload: buf},
			})

		case *flvtag.VideoData:
			if err := flvtag.EncodeVideoData(buf, d); err != nil {
				return err
			}
			return conn.Write(context.Background(), 6, flv.Timestamp, &rtmp.ChunkMessage{
				StreamID: streamID,
				Message:  &rtmpmsg.VideoMessage{Payload: buf},
			})

		case *flvtag.ScriptData:
			if err := flvtag.EncodeScriptData(buf, d); err != nil {
				return err
			}
			amfBuf := new(bytes.Buffer)
			amfEnc := rtmpmsg.NewAMFEncoder(amfBuf, rtmpmsg.EncodingTypeAMF0)
			if err := rtmpmsg.EncodeBodyAnyValues(amfEnc, &rtmpmsg.NetStreamSetDataFrame{
				Payload: buf.Bytes(),
			}); err != nil {
				return err
			}
			return conn.Write(context.Background(), 8, flv.Timestamp, &rtmp.ChunkMessage{
				StreamID: streamID,
				Message: &rtmpmsg.DataMessage{
					Name:     "@setDataFrame",
					Encoding: rtmpmsg.EncodingTypeAMF0,
					Body:     amfBuf,
				},
			})
		}

		return nil
	}
}
