// Package api implements api for pomerium desktop UI
package api

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"

	pb "github.com/pomerium/cli/proto"
	"github.com/pomerium/pomerium/pkg/protoutil"
)

var errTagIndexInconsistent = errors.New("tag index inconsistent. this is a bug")

type config struct {
	byID  map[string]*pb.Record
	byTag map[string]map[string]*pb.Record
}

func newConfig() *config {
	return &config{
		byID:  make(map[string]*pb.Record),
		byTag: make(map[string]map[string]*pb.Record),
	}
}

type configBackupProvider interface {
	BackupCorrupt() (string, error)
}

func recoverCorruptConfig(ls ConfigProvider, unmarshalErr error) (*config, error) {
	bp, ok := ls.(configBackupProvider)
	if !ok {
		return nil, fmt.Errorf("unmarshal: %w", unmarshalErr)
	}
	backupPath, backupErr := bp.BackupCorrupt()
	if backupErr != nil {
		log.Warn().Err(unmarshalErr).AnErr("backup_error", backupErr).
			Msg("corrupted config file could not be backed up; starting with empty config")
	} else {
		log.Warn().Err(unmarshalErr).Str("backup", backupPath).
			Msg("corrupted config file backed up; starting with empty config")
	}
	return newConfig(), nil
}

func loadConfig(ls ConfigProvider) (*config, error) {
	data, err := ls.Load()
	if err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}

	cfg := newConfig()

	if len(data) == 0 {
		return cfg, nil
	}

	a := new(anypb.Any)
	opts := protojson.UnmarshalOptions{DiscardUnknown: true}
	if err = opts.Unmarshal(data, a); err != nil {
		return recoverCorruptConfig(ls, err)
	}

	records := new(pb.Records)
	if err = anypb.UnmarshalTo(a, records, proto.UnmarshalOptions{}); err != nil {
		return recoverCorruptConfig(ls, err)
	}

	for _, r := range records.Records {
		cfg.upsert(r)
	}

	return cfg, nil
}

func (cfg *config) save(ls ConfigProvider) error {
	records := make([]*pb.Record, 0, len(cfg.byID))
	for _, rec := range cfg.byID {
		records = append(records, rec)
	}

	a := protoutil.NewAny(&pb.Records{Records: records})
	data, err := protojson.MarshalOptions{}.Marshal(a)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	if err = ls.Save(data); err != nil {
		return fmt.Errorf("save: %w", err)
	}

	return nil
}

func (cfg *config) clearTags(r *pb.Record) error {
	if r.Id == nil {
		return nil // new record
	}

	id := r.GetId()
	current, ok := cfg.byID[id]
	if !ok {
		return fmt.Errorf("expect record id=%s be in byID", id)
	}

	for _, t := range current.Tags {
		m, ok := cfg.byTag[t]
		if !ok {
			return fmt.Errorf("expect record id=%s with tag=%s be in byTag", id, t)
		}
		if _, ok = m[r.GetId()]; !ok {
			return fmt.Errorf("expect record id=%s with tag=%s be in byTag[]byID", id, t)
		}
		delete(m, id)
	}

	return nil
}

func (cfg *config) upsert(r *pb.Record) {
	id := r.GetId()
	if r.Id == nil {
		id = uuid.NewString()
		r.Id = &id
	}

	current := cfg.byID[id]
	if current != nil && r.Conn == nil {
		r.Conn = current.Conn
	}
	cfg.byID[id] = r

	// remove current tag assignments
	if current != nil {
		for _, t := range current.Tags {
			delete(cfg.byTag[t], id)
		}
	}
	// set new tag assignments
	for _, t := range r.Tags {
		m := cfg.byTag[t]
		if m == nil {
			m = make(map[string]*pb.Record)
			cfg.byTag[t] = m
		}
		m[id] = r
	}
	// rm empty tag assignments
	for tag, m := range cfg.byTag {
		if len(m) == 0 {
			delete(cfg.byTag, tag)
		}
	}
}

func (cfg *config) delete(id string) error {
	rec, ok := cfg.byID[id]
	if !ok {
		return errNotFound
	}

	delete(cfg.byID, id)
	for _, tag := range rec.GetTags() {
		m := cfg.byTag[tag]
		if m == nil {
			return errTagIndexInconsistent
		}
		delete(m, id)
		if len(m) == 0 {
			delete(cfg.byTag, tag)
		}
	}

	return nil
}

func (cfg *config) listAll() []*pb.Record {
	records := make([]*pb.Record, 0, len(cfg.byID))
	for _, r := range cfg.byID {
		records = append(records, r)
	}
	return records
}

func (cfg *config) listByIDs(ids []string) ([]*pb.Record, error) {
	var records []*pb.Record
	for _, id := range ids {
		r, ok := cfg.byID[id]
		if !ok {
			return nil, status.Error(codes.NotFound, id)
		}
		records = append(records, r)
	}
	return records, nil
}

func (cfg *config) listByTags(tags []string) ([]*pb.Record, error) {
	var records []*pb.Record
	for _, tag := range tags {
		m, ok := cfg.byTag[tag]
		if !ok {
			return nil, status.Error(codes.NotFound, tag)
		}
		for _, r := range m {
			records = append(records, r)
		}
	}
	return records, nil
}

func (cfg *config) getTags() []string {
	tags := make([]string, 0, len(cfg.byTag))
	for tag, m := range cfg.byTag {
		if len(m) > 0 {
			tags = append(tags, tag)
		}
	}
	return tags
}
