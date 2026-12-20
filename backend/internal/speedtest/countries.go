package speedtest

// CountryOption represents a selectable country in the Tool 4 Speed Test directory.
type CountryOption struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Flag        string `json:"flag"`
	Region      string `json:"region"`
	SearchQuery string `json:"search_query"`
}

// WellKnownCountries lists major local and overseas speed test destinations worldwide.
var WellKnownCountries = []CountryOption{
	// Southeast Asia & East Asia
	{Code: "KH", Name: "Cambodia", Flag: "🇰🇭", Region: "Asia-Pacific", SearchQuery: "Cambodia"},
	{Code: "HK", Name: "Hong Kong", Flag: "🇭🇰", Region: "Asia-Pacific", SearchQuery: "Hong Kong"},
	{Code: "SG", Name: "Singapore", Flag: "🇸🇬", Region: "Asia-Pacific", SearchQuery: "Singapore"},
	{Code: "TH", Name: "Thailand", Flag: "🇹🇭", Region: "Asia-Pacific", SearchQuery: "Thailand"},
	{Code: "VN", Name: "Vietnam", Flag: "🇻🇳", Region: "Asia-Pacific", SearchQuery: "Vietnam"},
	{Code: "MY", Name: "Malaysia", Flag: "🇲🇾", Region: "Asia-Pacific", SearchQuery: "Malaysia"},
	{Code: "ID", Name: "Indonesia", Flag: "🇮🇩", Region: "Asia-Pacific", SearchQuery: "Indonesia"},
	{Code: "PH", Name: "Philippines", Flag: "🇵🇭", Region: "Asia-Pacific", SearchQuery: "Philippines"},
	{Code: "LA", Name: "Laos", Flag: "🇱🇦", Region: "Asia-Pacific", SearchQuery: "Laos"},
	{Code: "MM", Name: "Myanmar", Flag: "🇲🇲", Region: "Asia-Pacific", SearchQuery: "Myanmar"},
	{Code: "JP", Name: "Japan", Flag: "🇯🇵", Region: "Asia-Pacific", SearchQuery: "Tokyo"},
	{Code: "KR", Name: "South Korea", Flag: "🇰🇷", Region: "Asia-Pacific", SearchQuery: "Seoul"},
	{Code: "TW", Name: "Taiwan", Flag: "🇹🇼", Region: "Asia-Pacific", SearchQuery: "Taiwan"},
	{Code: "IN", Name: "India", Flag: "🇮🇳", Region: "Asia-Pacific", SearchQuery: "India"},
	{Code: "AU", Name: "Australia", Flag: "🇦🇺", Region: "Asia-Pacific", SearchQuery: "Sydney"},
	{Code: "NZ", Name: "New Zealand", Flag: "🇳🇿", Region: "Asia-Pacific", SearchQuery: "Auckland"},

	// North & South America
	{Code: "US", Name: "United States (West)", Flag: "🇺🇸", Region: "Americas", SearchQuery: "Los Angeles"},
	{Code: "US-E", Name: "United States (East)", Flag: "🇺🇸", Region: "Americas", SearchQuery: "New York"},
	{Code: "CA", Name: "Canada", Flag: "🇨🇦", Region: "Americas", SearchQuery: "Toronto"},
	{Code: "BR", Name: "Brazil", Flag: "🇧🇷", Region: "Americas", SearchQuery: "Sao Paulo"},
	{Code: "MX", Name: "Mexico", Flag: "🇲🇽", Region: "Americas", SearchQuery: "Mexico City"},

	// Europe
	{Code: "GB", Name: "United Kingdom", Flag: "🇬🇧", Region: "Europe", SearchQuery: "London"},
	{Code: "DE", Name: "Germany", Flag: "🇩🇪", Region: "Europe", SearchQuery: "Frankfurt"},
	{Code: "FR", Name: "France", Flag: "🇫🇷", Region: "Europe", SearchQuery: "Paris"},
	{Code: "NL", Name: "Netherlands", Flag: "🇳🇱", Region: "Europe", SearchQuery: "Amsterdam"},
	{Code: "CH", Name: "Switzerland", Flag: "🇨🇭", Region: "Europe", SearchQuery: "Zurich"},
	{Code: "SE", Name: "Sweden", Flag: "🇸🇪", Region: "Europe", SearchQuery: "Stockholm"},
	{Code: "IT", Name: "Italy", Flag: "🇮🇹", Region: "Europe", SearchQuery: "Milan"},
	{Code: "ES", Name: "Spain", Flag: "🇪🇸", Region: "Europe", SearchQuery: "Madrid"},
	{Code: "PL", Name: "Poland", Flag: "🇵🇱", Region: "Europe", SearchQuery: "Warsaw"},

	// Middle East & Africa
	{Code: "AE", Name: "United Arab Emirates", Flag: "🇦🇪", Region: "Middle East & Africa", SearchQuery: "Dubai"},
	{Code: "TR", Name: "Turkey", Flag: "🇹🇷", Region: "Middle East & Africa", SearchQuery: "Istanbul"},
	{Code: "SA", Name: "Saudi Arabia", Flag: "🇸🇦", Region: "Middle East & Africa", SearchQuery: "Riyadh"},
	{Code: "ZA", Name: "South Africa", Flag: "🇿🇦", Region: "Middle East & Africa", SearchQuery: "Johannesburg"},
}

// FindCountryByCode returns the matching country or Cambodia as default.
func FindCountryByCode(code string) CountryOption {
	for _, c := range WellKnownCountries {
		if c.Code == code {
			return c
		}
	}
	return WellKnownCountries[0] // Cambodia
}
