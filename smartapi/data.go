package smartapi

import (
	"fmt"
	"time"
)

type MarketDataRequest struct {
	Mode           string              `json:"mode"`
	ExchangeTokens map[string][]string `json:"exchangeTokens"`
}

type MarketDataResponse struct {
	Fetched   []MarketQuote    `json:"fetched"`
	Unfetched []UnfetchedQuote `json:"unfetched"`
}

type MarketQuote struct {
	Exchange      string     `json:"exchange"`
	TradingSymbol string     `json:"tradingSymbol"`
	SymbolToken   string     `json:"symbolToken"`
	LTP           float64    `json:"ltp"`
	Open          float64    `json:"open"`
	High          float64    `json:"high"`
	Low           float64    `json:"low"`
	Close         float64    `json:"close"`
	LastTradeQty  int64      `json:"lastTradeQty"`
	ExchFeedTime  string     `json:"exchFeedTime"`
	ExchTradeTime string     `json:"exchTradeTime"`
	NetChange     float64    `json:"netChange"`
	PercentChange float64    `json:"percentChange"`
	AvgPrice      float64    `json:"avgPrice"`
	TradeVolume   int64      `json:"tradeVolume"`
	OpnInterest   int64      `json:"opnInterest"`
	LowerCircuit  float64    `json:"lowerCircuit"`
	UpperCircuit  float64    `json:"upperCircuit"`
	TotBuyQuan    int64      `json:"totBuyQuan"`
	TotSellQuan   int64      `json:"totSellQuan"`
	WeekLow52     float64    `json:"52WeekLow"`
	WeekHigh52    float64    `json:"52WeekHigh"`
	Depth         QuoteDepth `json:"depth"`
}

type QuoteDepth struct {
	Buy  []QuoteDepthLevel `json:"buy"`
	Sell []QuoteDepthLevel `json:"sell"`
}

type QuoteDepthLevel struct {
	Price    float64 `json:"price"`
	Quantity int64   `json:"quantity"`
	Orders   int64   `json:"orders"`
}

type UnfetchedQuote struct {
	Exchange    string `json:"exchange"`
	SymbolToken string `json:"symbolToken"`
	Message     string `json:"message"`
	ErrorCode   string `json:"errorCode"`
}

func (c *Client) GetMarketData(req *MarketDataRequest) (*MarketDataResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("market data request cannot be nil")
	}
	switch req.Mode {
	case QUOTE_MODE_LTP, QUOTE_MODE_OHLC, QUOTE_MODE_FULL:
	default:
		return nil, fmt.Errorf("quote mode must be LTP, OHLC, or FULL")
	}
	tokenCount := 0
	for _, tokens := range req.ExchangeTokens {
		tokenCount += len(tokens)
	}
	if tokenCount < 1 || tokenCount > 50 {
		return nil, fmt.Errorf("market data request must contain between 1 and 50 tokens across all exchanges")
	}

	var result MarketDataResponse
	if err := c.doRequest("POST", MARKET_DATA_ENDPOINT, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

type CandleDataRequest struct {
	Exchange    string `json:"exchange"`
	SymbolToken string `json:"symboltoken"`
	Interval    string `json:"interval"`
	FromDate    string `json:"fromdate"` // Format: "YYYY-MM-DD HH:MM"
	ToDate      string `json:"todate"`   // Format: "YYYY-MM-DD HH:MM"
}

type Candle struct {
	Time   time.Time `json:"time"`
	Open   float64   `json:"open,string"`
	High   float64   `json:"high,string"`
	Low    float64   `json:"low,string"`
	Close  float64   `json:"close,string"`
	Volume int64     `json:"volume,string,omitempty"`
	OI     int64     `json:"oi,string,omitempty"`
}

func (c *Client) GetCandleData(req *CandleDataRequest) ([]Candle, error) {

	var candleData []Candle
	var rawCandles [][]interface{}
	err := c.doRequest("POST", CANDLE_DATA_ENDPOINT, req, &rawCandles)
	if err != nil {
		return nil, err
	}
	for _, rc := range rawCandles {
		length := len(rc)
		oi := int64(0)
		if length > 6 {
			oi = int64(rc[6].(float64))
		}
		volume := int64(0)
		if length > 5 {
			volume = int64(rc[5].(float64))
		}
		// Convert timestamp string to Go time.Time
		timestampStr := rc[0].(string)
		loc, _ := time.LoadLocation("Asia/Kolkata")
		parsedTime, err := time.ParseInLocation("2006-01-02T15:04:05-07:00", timestampStr, loc)
		if err != nil {
			return nil, err
		}
		candle := Candle{
			Time:   parsedTime,
			Open:   rc[1].(float64),
			High:   rc[2].(float64),
			Low:    rc[3].(float64),
			Close:  rc[4].(float64),
			Volume: volume,
			OI:     oi,
		}
		candleData = append(candleData, candle)
	}
	return candleData, nil
}

type OptionGreek struct {
	Name        string  `json:"name"`
	Expiry      string  `json:"expiry"`
	StrikePrice float64 `json:"strikePrice,string"`
	Optiontype  string  `json:"optionType"`
	Delta       float64 `json:"delta,string"`
	Gamma       float64 `json:"gamma,string"`
	Theta       float64 `json:"theta,string"`
	Vega        float64 `json:"vega,string"`
	IV          float64 `json:"impliedVolatility,string"`
	TradeVolume float64 `json:"tradeVolume,string"`
}

func (c *Client) GetOptionGreeks(name string, expirydate string) ([]OptionGreek, error) {

	req := struct {
		Name       string `json:"name"`
		ExpiryDate string `json:"expirydate"`
	}{
		Name:       name,
		ExpiryDate: expirydate,
	}

	var result []OptionGreek
	err := c.doRequest("POST", OPTION_GREEKS_ENDPOINT, req, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}
