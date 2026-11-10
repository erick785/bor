// Copyright 2026 The Go-Ethereum Authors
// This file is part of the go-ethereum library.

package eth

import (
	"encoding/hex"
	"errors"
	"math/big"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/log"
)

const (
	peerScenarioEnabledEnv  = "BOR_DOWNLOADER_EXPERIMENT_ENABLED"
	peerScenarioNetworkEnv  = "BOR_DOWNLOADER_EXPERIMENT_NETWORK_ID"
	peerScenarioVictimsEnv  = "BOR_DOWNLOADER_EXPERIMENT_VICTIM_IDS"
	peerScenarioTDOffsetEnv = "BOR_DOWNLOADER_EXPERIMENT_TD_OFFSET"
	peerScenarioObserveEnv  = "BOR_DOWNLOADER_EXPERIMENT_OBSERVE_SYNC"
)

type peerScenario struct {
	networkID uint64
	victims   map[string]struct{}
	tdOffset  *big.Int
}

func parsePeerScenario(enabled, networkID, victimIDs, offsetText string) (*peerScenario, error) {
	if enabled != "1" {
		return nil, nil
	}
	network, err := strconv.ParseUint(networkID, 10, 64)
	if err != nil || network == 0 {
		return nil, errors.New("network ID must be a non-zero decimal integer")
	}
	offset := new(big.Int)
	if _, ok := offset.SetString(offsetText, 10); !ok || offset.Sign() <= 0 || offset.BitLen() > 100 {
		return nil, errors.New("TD offset must be a positive integer of at most 100 bits")
	}
	victims := make(map[string]struct{})
	for _, raw := range strings.Split(victimIDs, ",") {
		id := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "0x")))
		if len(id) != 64 {
			return nil, errors.New("each victim ID must be a 32-byte hexadecimal node ID")
		}
		if _, err := hex.DecodeString(id); err != nil {
			return nil, errors.New("victim ID must be hexadecimal")
		}
		victims[id] = struct{}{}
	}
	if len(victims) == 0 {
		return nil, errors.New("at least one victim ID is required")
	}
	return &peerScenario{networkID: network, victims: victims, tdOffset: offset}, nil
}

var (
	peerScenarioOnce sync.Once
	localScenario    *peerScenario
)

func downloaderPeerScenario() *peerScenario {
	peerScenarioOnce.Do(func() {
		cfg, err := parsePeerScenario(os.Getenv(peerScenarioEnabledEnv), os.Getenv(peerScenarioNetworkEnv), os.Getenv(peerScenarioVictimsEnv), os.Getenv(peerScenarioTDOffsetEnv))
		if err != nil {
			log.Error("Bor local downloader scenario disabled", "err", err)
			return
		}
		localScenario = cfg
		if cfg != nil {
			log.Warn("Bor local downloader scenario enabled", "network", cfg.networkID, "victims", len(cfg.victims), "tdOffset", cfg.tdOffset)
		}
	})
	return localScenario
}

func (cfg *peerScenario) targets(peerID string, networkID uint64) bool {
	if cfg == nil || networkID != cfg.networkID {
		return false
	}
	_, ok := cfg.victims[strings.ToLower(strings.TrimPrefix(peerID, "0x"))]
	return ok
}

func scenarioAdvertisedTD(peer *Peer, networkID uint64, td *big.Int) *big.Int {
	cfg := downloaderPeerScenario()
	if peer == nil || td == nil || !cfg.targets(peer.Peer.ID().String(), networkID) {
		return td
	}
	advertised := new(big.Int).Add(new(big.Int).Set(td), cfg.tdOffset)
	if advertised.BitLen() > 100 {
		peer.Log().Error("Bor scenario TD exceeds protocol status bound; using real TD", "realTD", td, "offset", cfg.tdOffset)
		return td
	}
	if advertised.BitLen() > 100 {
		peer.Log().Error("Bor scenario TD exceeds status limit; using real TD", "realTD", td, "offset", cfg.tdOffset)
		return td
	}
	peer.Log().Warn("Bor local downloader scenario advertising offset TD", "realTD", td, "advertisedTD", advertised)
	peer.scenarioHeaderWithholding.Store(true)
	return advertised
}

func scenarioSuppressHeaders(peer *Peer, requestID uint64) bool {
	cfg := downloaderPeerScenario()
	if cfg == nil || peer == nil || !peer.scenarioHeaderWithholding.Load() {
		return false
	}
	peer.Log().Warn("Bor local downloader scenario withholding header response", "requestID", requestID)
	return true
}

func ScenarioObservesSync() bool {
	return os.Getenv(peerScenarioObserveEnv) == "1"
}
