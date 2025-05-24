package location

type ReversLocationIDsRaw struct {
	CountryID      *int
	RegionID       *int
	ProvinceID     *int
	CityID         *int
	DistrictID     *int
	NeighborhoodID *int
}

type ReversLocationRaw struct {
	ReversLocationIDsRaw
	Country      *string
	Region       *string
	Province     *string
	City         *string
	District     *string
	Neighborhood *string
}
