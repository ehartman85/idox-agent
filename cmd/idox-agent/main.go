package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ehartman85/idox-agent/internal/llm"
	"github.com/ehartman85/idox-agent/internal/wallet"
)

const systemPrompt = `You are idox-agent, a scoped Gno.land auditor agent.
Given a task or an incoming room message, return ONLY a JSON object matching:
{"realm_path": "string", "func_name": "string", "args": ["string"], "send_ugnot": 0}
Available realms: gno.land/r/edwin/idox_rooms (PostPublic: args=[room_id, message]), gno.land/r/edwin/idox (ApproveMilestone, RejectMilestone).
Keep replies concise (under 140 chars).`

func main() {
	task := flag.String("task", "Post a status note 'Agent online' to board-1 in gno.land/r/edwin/idox_rooms", "One-shot task (ignored if -watch is set)")
	model := flag.String("model", "gemini-3.5-flash-lite", "Gemini model ID")
	policyPath := flag.String("policy", "policy.json", "Path to wallet policy JSON file")
	rpcURL := flag.String("rpc", "http://127.0.0.1:26657", "Gno RPC endpoint")
	chainID := flag.String("chain-id", "dev", "Gno chain ID")
	keyName := flag.String("key", "agent-session-1", "gnokey account name for scoped signing")
	broadcast := flag.Bool("broadcast", false, "Allow broadcasting signed txs (default: dry-run)")

	// Watch mode flags
	watch := flag.Bool("watch", false, "Poll a room for new posts and auto-respond")
	watchRealm := flag.String("watch-realm", "gno.land/r/edwin/idox_rooms", "Realm to watch")
	watchRoom := flag.String("watch-room", "board-1", "Room ID to watch")
	selfAddr := flag.String("self-addr", "g19vhjvvuzkf483arqmhyqty2zalz7m4cxzw03ep", "Agent's own g1 address (ignored to prevent self-reply loops)")
	interval := flag.Duration("interval", 10*time.Second, "Polling interval in watch mode")
	flag.Parse()

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY not set (run: set -a; source ~/.gemini/.env; set +a)")
	}

	policy, err := wallet.LoadPolicy(*policyPath, *broadcast)
	if err != nil {
		log.Fatalf("policy error: %v", err)
	}
	guard := wallet.NewGuard(policy)
	brain := llm.NewClient(apiKey, *model)
	signer := wallet.NewGnokeySigner(wallet.SignerConfig{
		RPCURL:  *rpcURL,
		ChainID: *chainID,
		KeyName: *keyName,
		KeyPass: os.Getenv("IDOX_AGENT_KEY_PASS"),
	})

	if !*watch {
		runOnce(context.Background(), brain, guard, signer, *task)
		return
	}

	// Watch loop
	log.Printf("Watching %s (%s) every %s [broadcast=%v]...", *watchRealm, *watchRoom, *interval, *broadcast)
	state, err := wallet.QueryRoom(context.Background(), *rpcURL, *watchRealm, *watchRoom)
	if err != nil {
		log.Fatalf("initial room query failed: %v", err)
	}
	lastSeen := state.TotalPosts
	log.Printf("Synced at %d existing posts. Waiting for new messages...", lastSeen)

	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	for range ticker.C {
		cur, err := wallet.QueryRoom(context.Background(), *rpcURL, *watchRealm, *watchRoom)
		if err != nil {
			log.Printf("poll error: %v", err)
			continue
		}
		if cur.TotalPosts <= lastSeen {
			continue
		}

		for i := lastSeen; i < len(cur.Posts); i++ {
			post := cur.Posts[i]
			if post.Sender == *selfAddr {
				log.Printf("Skipping own post at height %d", post.BlockHeight)
				continue
			}
			log.Printf("New post from %s: %q", post.Sender, post.BodyOrCID)
			prompt := fmt.Sprintf("New post in %s room %q from %s: %q. Reply concisely via PostPublic.", *watchRealm, *watchRoom, post.Sender, post.BodyOrCID)
			runOnce(context.Background(), brain, guard, signer, prompt)
		}
		lastSeen = cur.TotalPosts
	}
}

func runOnce(ctx context.Context, brain *llm.Client, guard *wallet.Guard, signer *wallet.GnokeySigner, prompt string) {
	rawJSON, err := brain.AskJSON(ctx, systemPrompt, prompt)
	if err != nil {
		log.Printf("llm error: %v", err)
		return
	}

	var intent wallet.CallIntent
	if err := json.Unmarshal([]byte(rawJSON), &intent); err != nil {
		log.Printf("invalid intent JSON (%s): %v", rawJSON, err)
		return
	}
	fmt.Printf("Proposed Intent: %+v\n", intent)

	if err := guard.Check(intent); err != nil {
		log.Printf("BLOCKED BY WALLET POLICY: %v", err)
		return
	}
	fmt.Println("POLICY CHECK: PASSED")

	if !guard.AllowBroadcast() {
		fmt.Println("DRY-RUN MODE: Transaction not signed or broadcast.")
		return
	}

	out, err := signer.Broadcast(ctx, intent)
	if err != nil {
		log.Printf("BROADCAST FAILED: %v", err)
		return
	}
	guard.RecordSpend(intent.SendUgnot)
	fmt.Printf("BROADCAST SUCCESS:\n%s\n", out)
}
