package product

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
)

//go:embed products.json
var productsJSON []byte

type Product struct {
	VendorId   uint16   `json:"vendorId"`
	Title      string   `json:"title"`
	SubTitle   string   `json:"subTitle"`
	Category   string   `json:"category"`
	ModelID    int      `json:"modelId,omitempty"`
	VendorType string   `json:"vendorType,omitempty"`
	Features   Features `json:"features,omitempty"`
}

type Features struct {
	ANC            *ANCFeature     `json:"anc,omitempty"`
	EQ             *EQFeature      `json:"eq,omitempty"`
	KeyFunction    *KeyFuncFeature `json:"key_function,omitempty"`
	ChannelBalance bool            `json:"channel_balance,omitempty"`
	FindEarphone   bool            `json:"find_earphone,omitempty"`
	DeviceName     bool            `json:"device_name,omitempty"`
	AutoOffTimer   *AutoOffFeature `json:"auto_off_timer,omitempty"`
	Settings       []SettingItem   `json:"settings,omitempty"`
}

type ANCFeature struct {
	Modes []ANCMode `json:"modes"`
}

type ANCMode struct {
	Name       string    `json:"name"`
	StartCmdID int       `json:"startcmdid"`
	EndCmdID   int       `json:"endcmdid"`
	DefaultCmd int       `json:"defaultcmd"`
	ViewType   int       `json:"viewtype"`
	Items      []ANCItem `json:"items,omitempty"`
}

type ANCItem struct {
	Name       string `json:"name"`
	StartCmdID int    `json:"startcmdid"`
	EndCmdID   int    `json:"endcmdid"`
}

type EQFeature struct {
	Bands          int      `json:"bands"`
	MinDB          int      `json:"mindb"`
	MaxDB          int      `json:"maxdb"`
	Freq           string   `json:"freq"`
	Characteristic string   `json:"characteristic"`
	Presets        []string `json:"presets"`
	PresetIndexes  []int    `json:"presetIndexes,omitempty"`
	// Protocol is the wire protocol when it differs from the DataBean preset
	// write; "bes0x20" selects the H4/BES SET_EQ_SETTING surface.
	Protocol string `json:"protocol,omitempty"`
}

type KeyFuncFeature struct {
	Events []KeyEvent `json:"events"`
}

type KeyEvent struct {
	Name      string   `json:"name"`
	Functions []string `json:"functions"`
}

type AutoOffFeature struct {
	CmdID  int `json:"cmdid"`
	Repeat int `json:"repeat"`
}

type SettingItem struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	CmdID *int   `json:"cmdid,omitempty"`
	Cmd   string `json:"cmd,omitempty"`
}

var productDatabase map[string]Product

func init() {
	productDatabase = make(map[string]Product)
	if err := json.Unmarshal(productsJSON, &productDatabase); err != nil {
		panic("failed to load product database: " + err.Error())
	}
}

// UnmarshalJSON accepts modelId as a JSON number, a numeric string, or null.
// The official catalog mixes all three encodings, and a strict int field made
// the whole embedded database fail to load.
func (p *Product) UnmarshalJSON(data []byte) error {
	type productAlias Product
	aux := struct {
		ModelID json.RawMessage `json:"modelId"`
		*productAlias
	}{productAlias: (*productAlias)(p)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	raw := bytes.TrimSpace(aux.ModelID)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		p.ModelID = 0
		return nil
	}
	var number int
	if err := json.Unmarshal(raw, &number); err == nil {
		p.ModelID = number
		return nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		value, convErr := strconv.Atoi(strings.TrimSpace(text))
		if convErr != nil {
			p.ModelID = 0
			return nil
		}
		p.ModelID = value
		return nil
	}
	var floatNumber float64
	if err := json.Unmarshal(raw, &floatNumber); err == nil {
		p.ModelID = int(floatNumber)
		return nil
	}
	p.ModelID = 0
	return nil
}

func Lookup(vendorId uint16) (*Product, bool) {
	key := strconv.Itoa(int(vendorId))
	p, ok := productDatabase[key]
	if !ok {
		return nil, false
	}
	return &p, true
}

func LookupByString(vendorIdStr string) (*Product, bool) {
	p, ok := productDatabase[vendorIdStr]
	if !ok {
		return nil, false
	}
	return &p, true
}

func Count() int {
	return len(productDatabase)
}
