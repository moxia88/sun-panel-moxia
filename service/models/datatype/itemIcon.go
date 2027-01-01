package datatype

type ItemIconIconInfo struct {
	ItemType int    `json:"itemType"`
	Src      string `json:"src"`
	Text     string `json:"text"`
	// BgColor  string `json:"bgColor"`
	BackgroundColor string `json:"backgroundColor"`
	FontColor       string `json:"fontColor,omitempty"`
	IconScale       int    `json:"iconScale,omitempty"`
}

// ItemIconUrl is one additional named address for the same site/card.
// The primary address remains ItemIcon.Url (with ItemIcon.LanUrl) for
// backwards compatibility with existing databases and exports.
type ItemIconUrl struct {
	Name   string `json:"name"`
	Url    string `json:"url"`
	LanUrl string `json:"lanUrl,omitempty"`
}
