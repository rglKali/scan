package scan

import (
	"errors"

	"github.com/ethereum/go-ethereum"
)

func extractParamsFromQuery(q ethereum.FilterQuery) (address string, block uint64, topics []string, err error) {
	if len(q.Addresses) != 1 {
		return "", 0, nil, errors.New("only one address supported")
	}

	address = q.Addresses[0].Hex()
	for _, topic := range q.Topics {
		if len(topic) > 1 {
			return "", 0, nil, errors.New("multiple OR topics not supported")
		}
		if len(topic) == 1 {
			topics = append(topics, topic[0].Hex())
		} else {
			topics = append(topics, "")
		}
	}

	if q.FromBlock != nil {
		block = q.FromBlock.Uint64()
	}
	return address, block, topics, nil
}
