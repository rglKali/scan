package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/ethereum/go-ethereum/common/hexutil"
)

type Client interface {
	ResolveLatestBlock(ctx context.Context) (uint64, error)
	GetLogs(ctx context.Context, address string, block uint64, topics []string) ([]Log, error)
}

type HttpClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type scanClient struct {
	client  HttpClient
	baseUrl string
	chainID uint64
	apiKey  string
}

var _ Client = (*scanClient)(nil)

func NewClient(client HttpClient, chainID uint64, apiKey string) Client {
	return &scanClient{
		client:  client,
		baseUrl: "https://api.etherscan.io/v2/api",
		chainID: chainID,
		apiKey:  apiKey,
	}
}

func (c *scanClient) ResolveLatestBlock(ctx context.Context) (uint64, error) {
	params := url.Values{}
	params.Set("chainid", strconv.FormatUint(c.chainID, 10))
	params.Set("module", "proxy")
	params.Set("action", "eth_blockNumber")
	params.Set("apikey", c.apiKey)

	url := c.baseUrl + "?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("http.NewRequestWithContext: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("http.Client.Do: %w", err)
	}
	defer resp.Body.Close()

	var res struct {
		Result string `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return 0, fmt.Errorf("json.NewDecoder: %w", err)
	}
	block, err := hexutil.DecodeUint64(EscapeNullHex(res.Result))
	if err != nil {
		return 0, fmt.Errorf("hexutil.DecodeUint64: %w", err)
	}
	return block, nil
}

func (c *scanClient) GetLogs(ctx context.Context, address string, block uint64, topics []string) ([]Log, error) {
	params := url.Values{}
	params.Set("chainid", strconv.FormatUint(c.chainID, 10))
	params.Set("module", "logs")
	params.Set("action", "getLogs")
	params.Set("fromBlock", strconv.FormatUint(block, 10))
	params.Set("address", address)
	for i, topic := range topics {
		if topic == "" {
			continue
		}
		params.Set(fmt.Sprintf("topic%d", i), topic)
		for j := range i {
			if topics[j] == "" {
				continue
			}
			params.Set(fmt.Sprintf("topic%d_%d_opr", j, i), "and")
		}
	}
	params.Set("page", "1")
	params.Set("offset", "1000")
	params.Set("apikey", c.apiKey)

	url := c.baseUrl + "?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("http.NewRequestWithContext: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http.Client.Do: %w", err)
	}
	defer resp.Body.Close()

	var res struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Result  []Log  `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("json.NewDecoder: %w", err)
	}
	if res.Status != "1" {
		return nil, fmt.Errorf("bscscan API error: %s", res.Message)
	}
	return res.Result, nil
}
