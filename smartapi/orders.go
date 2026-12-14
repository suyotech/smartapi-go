package smartapi

import "fmt"

type MarginCalculatorRequest struct {
	Positions []MarginPosition `json:"positions"`
}

type MarginPosition struct {
	Exchange    string  `json:"exchange"`
	Token       string  `json:"token"`
	Quantity    int     `json:"qty"`
	Price       float64 `json:"price"`
	ProductType string  `json:"productType"`
	TradeType   string  `json:"tradeType"`
	OrderType   string  `json:"orderType,omitempty"`
}

type MarginCalculatorResponse struct {
	TotalMarginRequired float64          `json:"totalMarginRequired"`
	MarginComponents    MarginComponents `json:"marginComponents"`
	MarginBreakup       []MarginBreakup  `json:"marginBreakup"`
	OptionsBuy          MarginOptionsBuy `json:"optionsBuy"`
}

type MarginComponents struct {
	NetPremium        float64 `json:"netPremium"`
	SpanMargin        float64 `json:"spanMargin"`
	MarginBenefit     float64 `json:"marginBenefit"`
	DeliveryMargin    float64 `json:"deliveryMargin"`
	NonNFOMargin      float64 `json:"nonNFOMargin"`
	TotOptionsPremium float64 `json:"totOptionsPremium"`
}

type MarginBreakup struct {
	Exchange            string  `json:"exchange"`
	ProductType         string  `json:"productType"`
	TotalMarginRequired float64 `json:"totalMarginRequired"`
}

type MarginOptionsBuy struct {
	TotOptionsPremium float64              `json:"totOptionsPremium"`
	OptionDetails     []MarginOptionDetail `json:"optionDetails"`
}

type MarginOptionDetail struct {
	Exchange      string  `json:"exchange"`
	ProductType   string  `json:"productType"`
	Token         string  `json:"token"`
	LotMultiplier int     `json:"lotMultiplier"`
	OptionPremium float64 `json:"optionPremium"`
}

func (c *Client) CalculateMargin(req *MarginCalculatorRequest) (*MarginCalculatorResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("margin calculator request cannot be nil")
	}
	if len(req.Positions) < 1 || len(req.Positions) > 50 {
		return nil, fmt.Errorf("margin calculator request must contain between 1 and 50 positions")
	}

	var result MarginCalculatorResponse
	if err := c.doRequest("POST", MARGIN_CALCULATOR_ENDPOINT, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

type PlaceOrderResponse struct {
	Script        string `json:"script"`
	OrderID       string `json:"orderid"`
	UniqueOrderID string `json:"uniqueorderid"`
}

type PlaceOrderRequest struct {
	Variety           string  `json:"variety"`
	TradingSymbol     string  `json:"tradingsymbol"`
	SymbolToken       string  `json:"symboltoken"`
	Exchange          string  `json:"exchange"`
	TransactionType   string  `json:"transactiontype"`
	OrderType         string  `json:"ordertype"`
	Quantity          int     `json:"quantity"`
	ProductType       string  `json:"producttype"`
	Price             float64 `json:"price,omitempty"`
	TriggerPrice      float64 `json:"triggerprice,omitempty"`
	SquareOff         float64 `json:"squareoff,omitempty"`
	StopLoss          float64 `json:"stoploss,omitempty"`
	TrailingStopLoss  float64 `json:"trailingStopLoss,omitempty"`
	DisclosedQuantity int     `json:"disclosedquantity,omitempty"`
	Duration          string  `json:"duration"`
	OrderTag          string  `json:"ordertag,omitempty"`
}

type ModifyOrderRequest struct {
	Variety       string  `json:"variety"`
	OrderID       string  `json:"orderid"`
	OrderType     string  `json:"ordertype"`
	ProductType   string  `json:"producttype"`
	Duration      string  `json:"duration"`
	Price         float64 `json:"price,string"`
	TriggerPrice  float64 `json:"triggerprice,string,omitempty"`
	Quantity      int     `json:"quantity,string"`
	TradingSymbol string  `json:"tradingsymbol"`
	SymbolToken   string  `json:"symboltoken"`
	Exchange      string  `json:"exchange"`
}

type ModifyOrderResponse struct {
	OrderID       string `json:"orderid"`
	UniqueOrderID string `json:"uniqueorderid"`
}

type CancelOrderRequest struct {
	Variety string `json:"variety"`
	OrderID string `json:"orderid"`
}

type OrderBook struct {
	Variety                 string  `json:"variety"`
	OrderType               string  `json:"ordertype"`
	ProductType             string  `json:"producttype"`
	Duration                string  `json:"duration"`
	Price                   float64 `json:"price"`
	TriggerPrice            float64 `json:"triggerprice"`
	Quantity                int64   `json:"quantity,string"`
	DisclosedQuantity       int64   `json:"disclosedquantity,string"`
	SquareOff               float64 `json:"squareoff"`
	StopLoss                float64 `json:"stoploss"`
	TrailingStopLoss        float64 `json:"trailingstoploss"`
	TradingSymbol           string  `json:"tradingsymbol"`
	TransactionType         string  `json:"transactiontype"`
	Exchange                string  `json:"exchange"`
	SymbolToken             string  `json:"symboltoken"`
	InstrumentType          string  `json:"instrumenttype"`
	StrikePrice             float64 `json:"strikeprice"`
	OptionType              string  `json:"optiontype"`
	ExpiryDate              string  `json:"expirydate"`
	LotSize                 int64   `json:"lotsize,string"`
	CancelSize              int64   `json:"cancelsize,string"`
	AveragePrice            float64 `json:"averageprice"`
	FilledShares            int64   `json:"filledshares,string"`
	UnfilledShares          int64   `json:"unfilledshares,string"`
	OrderID                 string  `json:"orderid"`
	Text                    string  `json:"text"`
	Status                  string  `json:"status"`
	OrderStatus             string  `json:"orderstatus"`
	UpdateTime              string  `json:"updatetime"`
	ExchangeTime            string  `json:"exchtime"`
	ExchangeOrderUpdateTime string  `json:"exchangeorderupdatetime"`
	FillID                  string  `json:"fillid"`
	FillTime                string  `json:"filltime"`
	ParentOrderID           string  `json:"parentorderid"`
	UniqueOrderID           string  `json:"uniqueorderid"`
	ExchangeOrderID         string  `json:"exchangeorderid"`
}

type TradeBook struct {
	Exchange        string  `json:"exchange"`
	ProductType     string  `json:"producttype"`
	TradingSymbol   string  `json:"tradingsymbol"`
	InstrumentType  string  `json:"instrumenttype"`
	SymbolGroup     string  `json:"symbolgroup"`
	StrikePrice     float64 `json:"strikeprice,string"`
	OptionType      string  `json:"optiontype"`
	ExpiryDate      string  `json:"expirydate"`
	MarketLot       int     `json:"marketlot,string"`
	Precision       int     `json:"precision,string"`
	Multiplier      float64 `json:"multiplier,string"`
	TradeValue      float64 `json:"tradevalue,string"`
	TransactionType string  `json:"transactiontype"`
	FillPrice       float64 `json:"fillprice,string"`
	FillSize        int     `json:"fillsize,string"`
	OrderID         string  `json:"orderid"`
	FillID          string  `json:"fillid"`
	FillTime        string  `json:"filltime"`
}

func (c *Client) PlaceOrder(orderReq *PlaceOrderRequest) (*PlaceOrderResponse, error) {

	var orderResp = &PlaceOrderResponse{}

	err := c.doRequest("POST", PLACE_ORDER_ENDPOINT, orderReq, orderResp)
	if err != nil {
		return nil, err
	}
	return orderResp, nil
}

func (c *Client) ModifyOrder(req *ModifyOrderRequest) (modifyResp *ModifyOrderResponse, err error) {

	err = c.doRequest("POST", MODITY_ORDER_ENDPOINT, req, modifyResp)

	return modifyResp, err
}

func (c *Client) CancelOrder(req *CancelOrderRequest) (err error) {

	err = c.doRequest("POST", CANCEL_ORDER_ENDPOINT, req, nil)

	return err
}

func (c *Client) GetOrderBook() (orderBook []OrderBook, err error) {

	err = c.doRequest("GET", ORDER_BOOK_ENDPOINT, nil, &orderBook)

	return orderBook, err
}

func (c *Client) GetTradeBook() (tradeBook []TradeBook, err error) {

	err = c.doRequest("GET", TRADE_BOOK_ENDPOINT, nil, &tradeBook)

	return tradeBook, err
}

func (c *Client) CancelAllOrders() error {
	orders, err := c.GetOrderBook()
	if err != nil {
		return err
	}

	for _, order := range orders {
		if !(order.Status == "open" || order.Status == "trigger pending") {
			continue
		}
		cancelReq := &CancelOrderRequest{
			Variety: VARIETY_NORMAL,
			OrderID: order.OrderID,
		}
		err := c.CancelOrder(cancelReq)
		if err != nil {
			return err
		}
	}
	return nil
}
