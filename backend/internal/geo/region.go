package geo

// LocationInfo holds human-readable region and country names for a coordinate.
type LocationInfo struct {
	LocationName string
	Country      string
}

type regionBox struct {
	minLat, maxLat float32
	minLng, maxLng float32
	locationName   string
	country        string
}

// Ordered from more specific countries/subregions to broader continental and oceanic regions.
var regions = []regionBox{
	// East & Southeast Asia
	{30.0, 46.0, 128.0, 146.0, "East Asia", "Japan"},
	{33.0, 39.0, 124.5, 130.5, "East Asia", "South Korea"},
	{21.5, 25.5, 119.5, 122.2, "East Asia", "Taiwan"},
	{4.5, 21.0, 116.5, 127.0, "Southeast Asia", "Philippines"},
	{-11.0, 6.0, 95.0, 141.0, "Southeast Asia", "Indonesia"},
	{1.0, 7.5, 99.5, 119.5, "Southeast Asia", "Malaysia"},
	{5.5, 20.5, 97.3, 105.7, "Southeast Asia", "Thailand"},
	{8.0, 23.4, 102.1, 109.5, "Southeast Asia", "Vietnam"},
	{18.0, 53.6, 73.5, 135.0, "East Asia", "China"},
	{41.5, 52.2, 87.5, 120.0, "East Asia", "Mongolia"},

	// South & Central Asia
	{6.0, 35.6, 68.0, 97.4, "South Asia", "India"},
	{23.5, 37.1, 60.8, 77.8, "South Asia", "Pakistan"},
	{20.5, 26.7, 88.0, 92.7, "South Asia", "Bangladesh"},
	{26.3, 30.5, 80.0, 88.2, "South Asia", "Nepal"},
	{5.8, 9.9, 79.5, 81.9, "South Asia", "Sri Lanka"},
	{40.5, 55.5, 46.5, 87.3, "Central Asia", "Kazakhstan"},
	{37.0, 45.6, 56.0, 73.2, "Central Asia", "Uzbekistan"},

	// Middle East
	{16.0, 32.2, 34.5, 55.7, "Middle East", "Saudi Arabia"},
	{22.5, 26.2, 51.5, 56.4, "Middle East", "United Arab Emirates"},
	{25.0, 39.8, 44.0, 63.3, "Middle East", "Iran"},
	{35.8, 42.1, 26.0, 44.8, "Middle East", "Turkey"},
	{29.5, 33.4, 34.2, 35.9, "Middle East", "Israel"},

	// Europe
	{49.8, 61.0, -8.6, 1.8, "Northern Europe", "United Kingdom"},
	{51.4, 55.5, -10.6, -5.9, "Northern Europe", "Ireland"},
	{47.2, 55.1, 5.8, 15.1, "Western Europe", "Germany"},
	{41.3, 51.1, -5.2, 9.6, "Western Europe", "France"},
	{36.0, 43.8, -9.3, 3.4, "Southern Europe", "Spain"},
	{36.9, 42.2, -9.5, -6.2, "Southern Europe", "Portugal"},
	{36.6, 47.1, 6.6, 18.5, "Southern Europe", "Italy"},
	{45.8, 47.8, 5.9, 10.5, "Western Europe", "Switzerland"},
	{50.7, 53.6, 3.3, 7.2, "Western Europe", "Netherlands"},
	{49.0, 54.9, 14.1, 24.2, "Central Europe", "Poland"},
	{55.3, 69.1, 10.9, 24.2, "Northern Europe", "Sweden"},
	{57.9, 71.2, 4.5, 31.2, "Northern Europe", "Norway"},
	{59.8, 70.1, 20.5, 31.6, "Northern Europe", "Finland"},
	{44.3, 52.4, 22.1, 40.2, "Eastern Europe", "Ukraine"},
	{50.0, 77.0, 30.0, 170.0, "Eurasia", "Russia"},

	// Africa
	{22.0, 31.7, 24.7, 36.9, "North Africa", "Egypt"},
	{27.6, 36.0, -13.2, -1.0, "North Africa", "Morocco"},
	{19.0, 37.1, -8.7, 12.0, "North Africa", "Algeria"},
	{4.2, 13.9, 2.6, 14.7, "West Africa", "Nigeria"},
	{-4.7, 5.1, 33.9, 41.9, "East Africa", "Kenya"},
	{3.4, 14.9, 33.0, 48.0, "East Africa", "Ethiopia"},
	{-34.9, -22.1, 16.4, 32.9, "Southern Africa", "South Africa"},
	{-35.0, 37.0, -18.0, 51.5, "Africa", "Africa"},

	// Americas
	{24.5, 49.4, -125.0, -66.9, "North America", "United States"},
	{51.2, 71.5, -170.0, -129.9, "North America", "United States"},
	{41.7, 83.2, -141.0, -52.6, "North America", "Canada"},
	{14.5, 32.7, -117.1, -86.7, "North America", "Mexico"},
	{-33.8, 5.3, -73.9, -34.7, "South America", "Brazil"},
	{-55.1, -21.7, -73.6, -53.6, "South America", "Argentina"},
	{-56.0, -17.5, -75.7, -66.9, "South America", "Chile"},
	{-4.2, 12.5, -79.0, -66.8, "South America", "Colombia"},
	{-18.4, -0.0, -81.4, -68.6, "South America", "Peru"},

	// Oceania
	{-43.7, -10.6, 113.0, 153.7, "Oceania", "Australia"},
	{-47.3, -34.3, 166.4, 178.6, "Oceania", "New Zealand"},

	// Broad continental / polar fallbacks
	{35.0, 71.0, -25.0, 45.0, "Europe", "Europe"},
	{-90.0, -60.0, -180.0, 180.0, "Antarctica", "Antarctica"},
	{66.5, 90.0, -180.0, 180.0, "Arctic Region", "Arctic Ocean"},
}

// Resolve maps a latitude/longitude pair to a human-readable region and country/area name.
func Resolve(lat, lng float32) LocationInfo {
	for _, r := range regions {
		if lat >= r.minLat && lat <= r.maxLat && lng >= r.minLng && lng <= r.maxLng {
			return LocationInfo{
				LocationName: r.locationName,
				Country:      r.country,
			}
		}
	}

	// Oceanic fallbacks for coordinates outside land/country boxes.
	switch {
	case lat < -60:
		return LocationInfo{LocationName: "Southern Ocean", Country: "Antarctica"}
	case lng >= 20 && lng <= 120 && lat <= 30:
		return LocationInfo{LocationName: "Indian Ocean", Country: "Indian Ocean"}
	case lng > -70 && lng < 20:
		if lat >= 0 {
			return LocationInfo{LocationName: "North Atlantic", Country: "Atlantic Ocean"}
		}
		return LocationInfo{LocationName: "South Atlantic", Country: "Atlantic Ocean"}
	default:
		if lat >= 0 {
			return LocationInfo{LocationName: "North Pacific", Country: "Pacific Ocean"}
		}
		return LocationInfo{LocationName: "South Pacific", Country: "Pacific Ocean"}
	}
}
