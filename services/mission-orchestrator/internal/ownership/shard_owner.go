package ownership

import (
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
)

var ErrInvalidShardConfiguration = errors.New("invalid shard configuration")

type ShardOwner struct {
	RegionID string
	ShardID  uint32
	OwnerID  string
	Token    uint64
}

func ShardFor(key string, shardCount uint32) (uint32, error) {
	if strings.TrimSpace(key) == "" || shardCount == 0 {
		return 0, ErrInvalidShardConfiguration
	}

	h := fnv.New64a()
	if _, err := h.Write([]byte(key)); err != nil {
		return 0, fmt.Errorf("hash shard key: %w", err)
	}
	return uint32(h.Sum64() % uint64(shardCount)), nil
}

func ValidateShardOwner(owner ShardOwner) error {
	if strings.TrimSpace(owner.RegionID) == "" ||
		strings.TrimSpace(owner.OwnerID) == "" ||
		owner.Token == 0 {
		return ErrInvalidShardConfiguration
	}
	return nil
}

func AuthorizeShardWrite(owner ShardOwner, expectedShard uint32, requestToken uint64) error {
	if err := ValidateShardOwner(owner); err != nil {
		return err
	}
	if owner.ShardID != expectedShard {
		return ErrInvalidShardConfiguration
	}
	return CheckFencing(owner.Token, requestToken)
}