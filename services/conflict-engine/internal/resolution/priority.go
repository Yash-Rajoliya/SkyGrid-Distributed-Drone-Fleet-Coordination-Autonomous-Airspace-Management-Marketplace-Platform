package resolution

import (
	"errors"
	"sort"
	"strings"
)

type MissionPriority struct {
	MissionID string
	DroneID   string
	Priority  int
	Deadline  int64
}

func RankMissions(missions []MissionPriority) ([]MissionPriority, error) {
	out := make([]MissionPriority, 0, len(missions))
	for _, m := range missions {
		mid := strings.TrimSpace(m.MissionID)
		did := strings.TrimSpace(m.DroneID)
		if mid == "" || did == "" {
			return nil, errors.New("mission and drone IDs are required")
		}
		m.MissionID = mid
		m.DroneID = did
		out = append(out, m)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		if out[i].Deadline != out[j].Deadline {
			return out[i].Deadline < out[j].Deadline
		}
		if out[i].MissionID != out[j].MissionID {
			return out[i].MissionID < out[j].MissionID
		}
		return out[i].DroneID < out[j].DroneID
	})
	return out, nil
}