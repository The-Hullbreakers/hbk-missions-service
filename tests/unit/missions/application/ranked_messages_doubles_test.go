package application_test

import (
	"context"

	"github.com/hbk/hbk-missions-service/internal/missions/application"
)

// rankedReaderStub is a hand-written double for RankedMessageReader.
// placements maps seasonID -> playerID -> placement; acked maps
// playerID + "\x00" + messageID -> acknowledged.
type rankedReaderStub struct {
	latestSeason string
	latestErr    error
	placements   map[string]map[string]*application.SeasonRecapPlacement
	placementErr error
	acked        map[string]bool
	ackErr       error
	calls        []string
}

func (s *rankedReaderStub) LatestRecapSeason(context.Context) (string, error) {
	s.calls = append(s.calls, "latest")
	return s.latestSeason, s.latestErr
}

func (s *rankedReaderStub) PublishedRecapPlacement(_ context.Context, seasonID, playerID string) (*application.SeasonRecapPlacement, error) {
	s.calls = append(s.calls, "placement:"+seasonID+":"+playerID)
	if s.placementErr != nil {
		return nil, s.placementErr
	}
	if byPlayer, ok := s.placements[seasonID]; ok {
		if p, ok := byPlayer[playerID]; ok {
			return p, nil
		}
	}
	return nil, nil
}

func (s *rankedReaderStub) Acknowledged(_ context.Context, playerID, messageID string) (bool, error) {
	s.calls = append(s.calls, "acked:"+playerID+":"+messageID)
	if s.ackErr != nil {
		return false, s.ackErr
	}
	return s.acked[playerID+"\x00"+messageID], nil
}

// rankedWriterStub is a hand-written double for RankedMessageWriter.
type rankedWriterStub struct {
	acks  map[string]bool
	err   error
	calls []string
}

func (s *rankedWriterStub) Acknowledge(_ context.Context, playerID, messageID string) error {
	s.calls = append(s.calls, "ack:"+playerID+":"+messageID)
	if s.err != nil {
		return s.err
	}
	if s.acks == nil {
		s.acks = map[string]bool{}
	}
	s.acks[playerID+"\x00"+messageID] = true
	return nil
}
