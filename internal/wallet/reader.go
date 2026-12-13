package wallet

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type RoomPost struct {
	Sender      string `json:"sender"`
	BodyOrCID   string `json:"body_or_cid"`
	BlockHeight int64  `json:"block_height"`
}

type RoomState struct {
	ID         string     `json:"id"`
	TotalPosts int        `json:"total_posts"`
	Posts      []RoomPost `json:"posts"`
	Error      string     `json:"error,omitempty"`
}

func QueryRoom(ctx context.Context, rpcURL, realmPath, roomID string) (RoomState, error) {
	dataArg := fmt.Sprintf("%s:json/room/%s", realmPath, roomID)
	cmd := exec.CommandContext(ctx, "gnokey", "query", "vm/qrender", "-remote", rpcURL, "-data", dataArg)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return RoomState{}, fmt.Errorf("gnokey query failed: %w\n%s", err, out.String())
	}

	// Extract the JSON payload from the "data: {...}" line
	var jsonPayload string
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "data: ") {
			jsonPayload = strings.TrimPrefix(line, "data: ")
			break
		}
	}
	if jsonPayload == "" {
		return RoomState{}, fmt.Errorf("no data line in gnokey output:\n%s", out.String())
	}

	var state RoomState
	if err := json.Unmarshal([]byte(jsonPayload), &state); err != nil {
		return RoomState{}, fmt.Errorf("parse room JSON (%s): %w", jsonPayload, err)
	}
	if state.Error != "" {
		return state, fmt.Errorf("realm error: %s", state.Error)
	}
	return state, nil
}
