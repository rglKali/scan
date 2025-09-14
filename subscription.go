package scan

import (
	"context"

	"github.com/ethereum/go-ethereum"
)

type bscScanSubscriptionPlaceholder struct {
	cancel context.CancelFunc
	errCh  chan error
}

var _ ethereum.Subscription = (*bscScanSubscriptionPlaceholder)(nil)

func (s *bscScanSubscriptionPlaceholder) Unsubscribe() {
	s.cancel()
	close(s.errCh)
}

func (s *bscScanSubscriptionPlaceholder) Err() <-chan error {
	return s.errCh
}
