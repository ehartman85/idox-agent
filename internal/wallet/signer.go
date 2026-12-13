package wallet

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type SignerConfig struct {
	RPCURL    string
	ChainID   string
	KeyName   string
	KeyPass   string // optional: piped to gnokey stdin for non-interactive runs
	GasFee    string
	GasWanted string
}

type GnokeySigner struct {
	Cfg SignerConfig
}

func NewGnokeySigner(cfg SignerConfig) *GnokeySigner {
	if cfg.GasFee == "" {
		cfg.GasFee = "1000000ugnot"
	}
	if cfg.GasWanted == "" {
		cfg.GasWanted = "10000000"
	}
	return &GnokeySigner{Cfg: cfg}
}

func (s *GnokeySigner) Broadcast(ctx context.Context, intent CallIntent) (string, error) {
	args := []string{
		"maketx", "call",
		"-pkgpath", intent.RealmPath,
		"-func", intent.FuncName,
		"-gas-fee", s.Cfg.GasFee,
		"-gas-wanted", s.Cfg.GasWanted,
		"-broadcast",
		"-chainid", s.Cfg.ChainID,
		"-remote", s.Cfg.RPCURL, "-insecure-password-stdin",
	}

	for _, a := range intent.Args {
		args = append(args, "-args", a)
	}
	if intent.SendUgnot > 0 {
		args = append(args, "-send", fmt.Sprintf("%dugnot", intent.SendUgnot))
	}
	args = append(args, s.Cfg.KeyName)

	cmd := exec.CommandContext(ctx, "gnokey", args...)
	if s.Cfg.KeyPass != "" {
		cmd.Stdin = strings.NewReader(s.Cfg.KeyPass + "\n")
	}

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("gnokey broadcast failed: %w\n%s", err, out.String())
	}
	return out.String(), nil
}
