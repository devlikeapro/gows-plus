package gows

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samber/lo"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// SendStatusMessage sends a status message to a Broadcast list.
func (gows *GoWS) SendStatusMessage(ctx context.Context, to types.JID, msg *waE2E.Message, extra whatsmeow.SendRequestExtra) (*whatsmeow.SendResponse, error) {
	var err error

	allParticipants := extra.Participants
	if len(allParticipants) == 0 {
		// No participants provided, fetch them
		allParticipants, err = gows.int.GetBroadcastListParticipants(ctx, to)
		if err != nil {
			return nil, err
		}
	}

	pns := lo.Filter(allParticipants, func(p types.JID, _ int) bool {
		return p.Server == types.DefaultUserServer
	})
	lids, err := getManyLIDsForPNs(ctx, gows.Store.LIDs, lo.Map(pns, func(p types.JID, _ int) types.JID {
		return p.ToNonAD()
	}))
	if err != nil {
		return nil, fmt.Errorf("failed to get LIDs for status participants: %w", err)
	}
	validParticipants := statusRecipients(allParticipants, lids, gows.Store.GetJID(), gows.Store.GetLID())
	if len(validParticipants) == 0 {
		return nil, errors.New("no status recipients")
	}

	participantsBatchSize := statusParticipantsBatchSize
	if len(extra.Participants) > 0 {
		// If participants are provided, use the batch size of the participants
		participantsBatchSize = len(validParticipants)
	}

	batches := lo.Chunk(validParticipants, participantsBatchSize)
	if extra.ID == "" {
		extra.ID = gows.Client.GenerateMessageID()
	}

	errs := make([]error, 0)
	lidCount := lo.CountBy(validParticipants, func(p types.JID) bool {
		return p.Server == types.HiddenUserServer
	})
	gows.Log.Infof(
		"Sending status message (%s) in %d batches - %d participants in total (%d lid, %d pn), %d per batch, %d given",
		extra.ID,
		len(batches),
		len(validParticipants),
		lidCount,
		len(validParticipants)-lidCount,
		participantsBatchSize,
		len(allParticipants),
	)
	for index, participants := range batches {
		batchExtra := extra
		batchExtra.Participants = participants
		// Give the server room to acknowledge a large batch. Without this the
		// whatsmeow default (75s) applies, and a batch that is actually delivered
		// is reported as "timed out waiting for message send response".
		if statusBatchTimeout > 0 {
			batchExtra.Timeout = statusBatchTimeout
		}

		_, err := gows.Client.SendMessage(ctx, to, msg, batchExtra)
		if err != nil {
			gows.Log.Errorf("Failed to send message (%s) to (batch %d/%d): %v", extra.ID, index+1, len(batches), err)
			errs = append(errs, fmt.Errorf("batch %d: %w", index+1, err))
		} else {
			gows.Log.Infof("Sending status message (%s) to %d participants (batch %d/%d) - success", extra.ID, len(participants), index+1, len(batches))
		}
	}

	if len(errs) > 0 {
		err = errors.Join(errs...)
		gows.Log.Errorf("Failed to send status message (%s): %v", extra.ID, err)
		return nil, err
	}

	gows.Log.Infof("Sending status message (%s) - success", extra.ID)

	result := &whatsmeow.SendResponse{
		ID:        extra.ID,
		Timestamp: time.Now(),
	}
	return result, nil
}

// statusRecipients builds the status fanout list: user JIDs as LIDs when the mapping is known,
// own account first (so own devices are always in the first batch), no duplicates.
func statusRecipients(participants []types.JID, lids map[types.JID]types.JID, ownPN, ownLID types.JID) []types.JID {
	own := ownLID.ToNonAD()
	if own.IsEmpty() {
		own = ownPN.ToNonAD()
	}
	if own.IsEmpty() {
		return nil
	}
	isOwn := func(jid types.JID) bool {
		return jid.User == ownPN.User || jid.User == ownLID.User
	}

	result := []types.JID{own}
	seen := map[types.JID]bool{own: true}
	for _, p := range participants {
		jid := p.ToNonAD()
		if jid.Server != types.DefaultUserServer && jid.Server != types.HiddenUserServer {
			continue
		}
		if lid, ok := lids[jid]; ok && !lid.IsEmpty() {
			jid = lid.ToNonAD()
		}
		if isOwn(jid) || seen[jid] {
			continue
		}
		seen[jid] = true
		result = append(result, jid)
	}
	return result
}

// PopulateContextInfoWithReshareStatus sets whether contacts can reshare the status
func (gows *GoWS) PopulateContextInfoWithReshareStatus(info *waE2E.ContextInfo, canBeReshared bool) *waE2E.ContextInfo {
	if info == nil {
		info = &waE2E.ContextInfo{}
	}
	if info.FeatureEligibilities == nil {
		info.FeatureEligibilities = &waE2E.ContextInfo_FeatureEligibilities{}
	}
	info.FeatureEligibilities.CanBeReshared = proto.Bool(canBeReshared)
	return info
}
