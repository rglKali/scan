package scan

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/rglKali/scan/client"
	"github.com/rglKali/scan/cursor"
)

const SinkChannelCap = 128

type scanFilterer struct {
	scanClient  client.Client
	refreshRate time.Duration
}

var _ bind.ContractFilterer = (*scanFilterer)(nil)

func NewScanFilterer(scanClient client.Client, refreshRate time.Duration) bind.ContractFilterer {
	return &scanFilterer{scanClient: scanClient, refreshRate: refreshRate}
}

func (f *scanFilterer) FilterLogs(ctx context.Context, q ethereum.FilterQuery) ([]types.Log, error) {
	// Get the latest block, if not specified
	if q.ToBlock == nil {
		latest, err := f.scanClient.ResolveLatestBlock(ctx)
		if err != nil {
			return nil, fmt.Errorf("getLatestBlock: %w", err)
		}
		q.ToBlock = new(big.Int).SetUint64(latest)
	}

	// Subscribe to logs
	sink := make(chan types.Log, SinkChannelCap)
	sub, err := f.SubscribeFilterLogs(ctx, q, sink)
	if err != nil {
		return nil, fmt.Errorf("SubscribeFilterLogs: %w", err)
	}
	defer sub.Unsubscribe()

	// Collect logs until context is done or subscription ends
	var logs []types.Log
	for {
		select {
		case log := <-sink:
			logs = append(logs, log)
		case err := <-sub.Err():
			if err != nil {
				return nil, fmt.Errorf("subscription error: %w", err)
			}
			return logs, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (f *scanFilterer) SubscribeFilterLogs(ctx context.Context, q ethereum.FilterQuery, sink chan<- types.Log) (ethereum.Subscription, error) {
	// Validate the query
	address, block, topics, err := extractParamsFromQuery(q)
	if err != nil {
		return nil, fmt.Errorf("extractParamsFromQuery: %w", err)
	}

	cursor := cursor.NewMemoryCursor(block)
	errCh := make(chan error)
	ctx, cancel := context.WithCancel(ctx)

	var worker = func() {
		defer cancel()
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(f.refreshRate):
				// Poll for new logs
				logs, err := f.scanClient.GetLogs(ctx, address, cursor.Block(ctx), topics)
				if err != nil {
					errCh <- fmt.Errorf("client.GetLogs: %w", err)
					break
				}

				for _, log := range logs {
					select {
					case <-ctx.Done():
						return
					default:
					}

					l, err := log.AsEthLog()
					if err != nil {
						errCh <- fmt.Errorf("log.AsEthLog: %w", err)
						continue
					}

					// Update the cursor
					if cursor.Update(ctx, l.BlockNumber, l.TxIndex, l.Index) {
						sink <- l
					}
				}
			}
		}
	}

	// Run in the goroutine to allow for returning a subscription placeholder
	go worker()
	return &bscScanSubscriptionPlaceholder{cancel, errCh}, nil
}
