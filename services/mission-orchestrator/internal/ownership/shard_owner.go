package ownership

import (
	"errors"
	"fmt"
	"hash/fnv"
)

var ErrInvalidShardConfiguration = errors.New("invalid shard configuration")

type ShardOwner struct {
	RegionID string
	ShardID  uint32
	OwnerID  string
	Token    uint64
}

func ShardFor(key string, shardCount uint32) (uint32, error) {
	if key == "" || shardCount == 0 {
		return 0, ErrInvalidShardConfiguration
	}

	h := fnv.New64a()
	if _, err := h.Write([]byte(key)); err != nil {
		return 0, fmt.Errorf("hash shard key: %w", err)
	}
	return uint32(h.Sum64() % uint64(shardCount)), nil
}

func ValidateShardOwner(owner ShardOwner) error {
	if owner.RegionID == "" || owner.OwnerID == "" || owner.Token == 0 {
		return ErrInvalidShardConfiguration
	}
	return nil
}