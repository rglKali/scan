package client

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
)

type Log struct {
	Address          string   `json:"address"`
	Topics           []string `json:"topics"`
	Data             string   `json:"data"`
	BlockNumber      string   `json:"blockNumber"`
	TimeStamp        string   `json:"timeStamp"`
	GasPrice         string   `json:"gasPrice"`
	GasUsed          string   `json:"gasUsed"`
	LogIndex         string   `json:"logIndex"`
	TransactionHash  string   `json:"transactionHash"`
	TransactionIndex string   `json:"transactionIndex"`
}

func (log Log) AsEthLog() (types.Log, error) {
	blockNumber, err := hexutil.DecodeUint64(EscapeNullHex(log.BlockNumber))
	if err != nil {
		return types.Log{}, fmt.Errorf("hexutil.DecodeUint64: %w", err)
	}
	txIndex, err := hexutil.DecodeUint64(EscapeNullHex(log.TransactionIndex))
	if err != nil {
		return types.Log{}, fmt.Errorf("hexutil.DecodeUint64: %w", err)
	}
	logIndex, err := hexutil.DecodeUint64(EscapeNullHex(log.LogIndex))
	if err != nil {
		return types.Log{}, fmt.Errorf("hexutil.DecodeUint64: %w", err)
	}
	blockTimestamp, err := hexutil.DecodeUint64(EscapeNullHex(log.TimeStamp))
	if err != nil {
		return types.Log{}, fmt.Errorf("hexutil.DecodeUint64: %w", err)
	}
	return types.Log{
		Address:        common.HexToAddress(log.Address),
		Topics:         MapSlice(log.Topics, common.HexToHash),
		Data:           common.FromHex(EscapeNullHex(log.Data)),
		BlockNumber:    blockNumber,
		TxHash:         common.HexToHash(log.TransactionHash),
		TxIndex:        uint(txIndex),
		Index:          uint(logIndex),
		BlockTimestamp: blockTimestamp,
	}, nil
}
