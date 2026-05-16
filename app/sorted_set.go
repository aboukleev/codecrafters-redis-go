package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
)

var sortedSets = make(map[string]map[string]float64)

func init() {
	zadd.register()
	zrank.register()
	zrange.register()
	zcard.register()
	zscore.register()
	zrem.register()

	geoadd.register()
	geopos.register()
	geodist.register()
	geosearch.register()
}

var zadd = command{
	name: "ZADD",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "ZADD", "key", "score", "member"); err != nil {
			return result{}, err
		}
		key := args[0]
		score, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			return result{}, err
		}
		member := args[2]
		if _, ok := sortedSets[key]; !ok {
			sortedSets[key] = make(map[string]float64)
		}
		if _, ok := sortedSets[key][member]; ok {
			sortedSets[key][member] = score
			return result{msg{INT_T, 0, 0}, true, nil}, nil
		} else {
			sortedSets[key][member] = score
			return result{msg{INT_T, 1, 0}, true, nil}, nil
		}

	},
}

var geoadd = command{
	name: "GEOADD",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "GEOADD", "key", "longitude", "latitude", "member"); err != nil {
			return result{}, err
		}
		key := args[0]
		coord, err := parseCoordinates(args[1], args[2])
		if err != nil {
			return result{}, err
		}
		member := args[3]
		if _, ok := sortedSets[key]; !ok {
			sortedSets[key] = make(map[string]float64)
		}
		if _, ok := sortedSets[key][member]; ok {
			sortedSets[key][member] = float64(encode(coord))
			return result{msg{INT_T, 0, 0}, true, nil}, nil
		} else {
			sortedSets[key][member] = float64(encode(coord))
			return result{msg{INT_T, 1, 0}, true, nil}, nil
		}

	},
}

var geopos = command{
	name: "GEOPOS",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "GEOPOS", "key", "location"); err != nil {
			return result{}, err
		}

		s, okkey := sortedSets[args[0]]

		res := make([]msg, len(args[1:]))
		for i, v := range args[1:] {
			if !okkey {
				res[i] = msg{NIL_ARRAY_T, nil, 0}
			} else if cordenc, ok := s[v]; ok {
				decoded := decode(uint64(cordenc))
				res[i] = msg{ARR_STRING_T,
					[]string{
						fmt.Sprintf("%.12f", decoded.Longitude),
						fmt.Sprintf("%.12f", decoded.Latitude)}, 0}
			} else {
				res[i] = msg{NIL_ARRAY_T, nil, 0}
			}
		}

		return result{msg{ARRAY_OF_MSG_T, res, 0}, false, nil}, nil
	},
}

// GEOSEARCH places FROMLONLAT 2 48 BYRADIUS 100 m
var geosearch = command{
	name: "GEOSEARCH",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "GEOSEARCH", "key",
			"FROMLONLAT", "longitude", "latitude",
			"BYRADIUS", "radisus", "unit"); err != nil {
			return result{}, err
		}
		s, ok := sortedSets[args[0]]
		if !ok {
			return result{msg{NIL_ARRAY_T, nil, 0}, false, nil}, nil
		}

		center, err := parseCoordinates(args[2], args[3])
		if err != nil {
			return result{}, err
		}
		fmt.Printf("center %.12f %12f \n", center.Latitude, center.Latitude)

		distM, err := parseDistance(args[5], args[6])
		if err != nil {
			return result{}, err
		}
		fmt.Printf("meters %.12f \n", distM)

		res := []string{}
		for k, v := range s {
			c := decode(uint64(v))
			dist := hsDist(degPos(center.Latitude, center.Longitude), degPos(c.Latitude, c.Latitude))
			fmt.Printf("%s coord %.12f %12f. Dist from center: %.12f\n", k, c.Latitude, c.Latitude, dist)
			if hsDist(degPos(center.Latitude, center.Longitude), degPos(c.Latitude, c.Latitude)) <= distM {
				res = append(res, k)
			}
		}

		return result{msg{ARR_STRING_T, res, 0}, false, nil}, nil
	},
}

var geodist = command{
	name: "GEODIST",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "GEODIST", "key", "location1", "locattion2"); err != nil {
			return result{}, err
		}

		s, ok := sortedSets[args[0]]
		if !ok {
			return result{msg{NIL_BULK_STRING_T, nil, 0}, false, nil}, nil
		}
		l1, ok := s[args[1]]
		if !ok {
			return result{msg{NIL_BULK_STRING_T, nil, 0}, false, nil}, nil
		}
		cord1 := decode(uint64(l1))
		l2, ok := s[args[2]]
		if !ok {
			return result{msg{NIL_BULK_STRING_T, nil, 0}, false, nil}, nil
		}
		cord2 := decode(uint64(l2))
		return result{msg{BULK_STRING_T, fmt.Sprintf("%.5f",
			hsDist(degPos(cord1.Latitude, cord1.Longitude),
				degPos(cord2.Latitude, cord2.Longitude))), 0}, false, nil}, nil
	},
}

var zrank = command{
	name: "ZRANK",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "ZRANK", "key", "member"); err != nil {
			return result{}, err
		}
		key := args[0]
		member := args[1]
		if _, ok := sortedSets[key]; !ok {
			return result{msg{NIL_BULK_STRING_T, 0, 0}, false, nil}, nil
		}
		if val, ok := sortedSets[key][member]; !ok {
			return result{msg{NIL_BULK_STRING_T, 0, 0}, false, nil}, nil
		} else {
			r := 0
			for k, v := range sortedSets[key] {
				if v < val {
					r++
				} else if v == val && k < member {
					r++
				}
			}
			return result{msg{INT_T, r, 0}, false, nil}, nil
		}
	},
}

var zrange = command{
	name: "ZRANGE",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "ZRANGE", "key", "from", "toIncluding"); err != nil {
			return result{}, err
		}
		key := args[0]
		ms, ok := sortedSets[key]
		if !ok {
			return result{msg{ARR_STRING_T, []string{}, 0}, false, nil}, nil
		}
		from, err := strconv.Atoi(args[1])
		if err != nil {
			return result{}, err
		}
		if from >= len(ms) {
			return result{msg{ARR_STRING_T, []string{}, 0}, false, nil}, nil
		}
		if from < 0 {
			from = max(len(ms)+from, 0)
		}
		toIncl, err := strconv.Atoi(args[2])
		if err != nil {
			return result{}, err
		}
		if toIncl < 0 {
			toIncl = max(len(ms)+toIncl, 0)
		}
		toIncl = min(toIncl, len(ms)-1)
		if from > toIncl {
			return result{msg{ARR_STRING_T, []string{}, 0}, false, nil}, nil
		}

		type mWithSc struct {
			member string
			score  float64
		}

		scored := []mWithSc{}
		for k, v := range ms {
			scored = append(scored, mWithSc{k, v})
		}

		sort.Slice(scored, func(i int, j int) bool {
			return scored[i].score < scored[j].score ||
				(scored[i].score == scored[j].score && scored[i].member < scored[j].member)
		})

		sorted := make([]string, len(scored[from:toIncl+1]))

		for i, m := range scored[from : toIncl+1] {
			sorted[i] = m.member
		}

		return result{msg{ARR_STRING_T, sorted, 0}, false, nil}, nil
	},
}

var zcard = command{
	name: "ZCARD",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "ZCARD", "key"); err != nil {
			return result{}, err
		}
		return result{msg{INT_T, len(sortedSets[args[0]]), 0}, false, nil}, nil
	},
}

var zscore = command{
	name: "ZSCORE",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "ZSCORE", "key", "member"); err != nil {
			return result{}, err
		}
		s, ok := sortedSets[args[0]]
		if !ok {
			return result{msg{NIL_BULK_STRING_T, nil, 0}, false, nil}, nil
		}
		score, ok := s[args[1]]
		if !ok {
			return result{msg{NIL_BULK_STRING_T, nil, 0}, false, nil}, nil
		} else {
			return result{msg{BULK_STRING_T, fmt.Sprintf("%.12f", score), 0}, false, nil}, nil
		}

	},
}

var zrem = command{
	name: "ZREM",
	handler: func(cl *client, m msg) (result, error) {
		args := m.val.([]string)[1:]
		if err := validateNumOfArgs(args, "ZSCORE", "key", "member"); err != nil {
			return result{}, err
		}
		s, ok := sortedSets[args[0]]
		if !ok {
			return result{msg{INT_T, 0, 0}, false, nil}, nil
		}
		_, ok = s[args[1]]
		if !ok {
			return result{msg{INT_T, 0, 0}, false, nil}, nil
		} else {
			delete(s, args[1])
			return result{msg{INT_T, 1, 0}, false, nil}, nil
		}

	},
}

//encodes long and latitude

const (
	MIN_LATITUDE  = -85.05112878
	MAX_LATITUDE  = 85.05112878
	MIN_LONGITUDE = -180.0
	MAX_LONGITUDE = 180.0

	LATITUDE_RANGE  = MAX_LATITUDE - MIN_LATITUDE
	LONGITUDE_RANGE = MAX_LONGITUDE - MIN_LONGITUDE
)

func spreadInt32ToInt64(v uint32) uint64 {
	result := uint64(v)
	result = (result | (result << 16)) & 0x0000FFFF0000FFFF
	result = (result | (result << 8)) & 0x00FF00FF00FF00FF
	result = (result | (result << 4)) & 0x0F0F0F0F0F0F0F0F
	result = (result | (result << 2)) & 0x3333333333333333
	result = (result | (result << 1)) & 0x5555555555555555
	return result
}

func interleave(x, y uint32) uint64 {
	xSpread := spreadInt32ToInt64(x)
	ySpread := spreadInt32ToInt64(y)
	yShifted := ySpread << 1
	return xSpread | yShifted
}

func encode(coord Coordinates) uint64 {
	// Normalize to the range 0-2^26
	normalizedLatitude := math.Pow(2, 26) * (coord.Latitude - MIN_LATITUDE) / LATITUDE_RANGE
	normalizedLongitude := math.Pow(2, 26) * (coord.Longitude - MIN_LONGITUDE) / LONGITUDE_RANGE

	// Truncate to integers
	latInt := uint32(normalizedLatitude)
	lonInt := uint32(normalizedLongitude)

	return interleave(latInt, lonInt)
}

//decodes longitude and latitude

type Coordinates struct {
	Latitude  float64
	Longitude float64
}

func compactInt64ToInt32(v uint64) uint32 {
	result := v & 0x5555555555555555
	result = (result | (result >> 1)) & 0x3333333333333333
	result = (result | (result >> 2)) & 0x0F0F0F0F0F0F0F0F
	result = (result | (result >> 4)) & 0x00FF00FF00FF00FF
	result = (result | (result >> 8)) & 0x0000FFFF0000FFFF
	result = (result | (result >> 16)) & 0x00000000FFFFFFFF
	return uint32(result)
}

func convertGridNumbersToCoordinates(gridLatitudeNumber, gridLongitudeNumber uint32) Coordinates {
	// Calculate the grid boundaries
	gridLatitudeMin := MIN_LATITUDE + LATITUDE_RANGE*(float64(gridLatitudeNumber)/math.Pow(2, 26))
	gridLatitudeMax := MIN_LATITUDE + LATITUDE_RANGE*(float64(gridLatitudeNumber+1)/math.Pow(2, 26))
	gridLongitudeMin := MIN_LONGITUDE + LONGITUDE_RANGE*(float64(gridLongitudeNumber)/math.Pow(2, 26))
	gridLongitudeMax := MIN_LONGITUDE + LONGITUDE_RANGE*(float64(gridLongitudeNumber+1)/math.Pow(2, 26))

	// Calculate the center point of the grid cell
	latitude := (gridLatitudeMin + gridLatitudeMax) / 2
	longitude := (gridLongitudeMin + gridLongitudeMax) / 2

	return Coordinates{Latitude: latitude, Longitude: longitude}
}

func decode(geoCode uint64) Coordinates {
	// Align bits of both latitude and longitude to take even-numbered position
	y := geoCode >> 1
	x := geoCode

	// Compact bits back to 32-bit ints
	gridLatitudeNumber := compactInt64ToInt32(x)
	gridLongitudeNumber := compactInt64ToInt32(y)

	return convertGridNumbersToCoordinates(gridLatitudeNumber, gridLongitudeNumber)
}

// distance between two positions
func hsDist(p1, p2 pos) float64 {
	return 2 * rEarth * math.Asin(math.Sqrt(haversine(p2.φ-p1.φ)+
		math.Cos(p1.φ)*math.Cos(p2.φ)*haversine(p2.ψ-p1.ψ)))
}

func haversine(θ float64) float64 {
	return .5 * (1 - math.Cos(θ))
}

type pos struct {
	φ float64 // latitude, radians
	ψ float64 // longitude, radians
}

func degPos(lat, lon float64) pos {
	return pos{lat * math.Pi / 180, lon * math.Pi / 180}
}

func parseCoordinates(longit, latit string) (Coordinates, error) {
	lg, err := strconv.ParseFloat(longit, 64)
	if err != nil {
		return Coordinates{}, err
	}
	if lg < -180 || lg > 180 {
		return Coordinates{}, errors.New("Invalid longitude")
	}

	lat, err := strconv.ParseFloat(latit, 64)
	if err != nil {
		return Coordinates{}, err
	}
	if lat < -85.05112878 || lat > 85.05112878 {
		return Coordinates{}, errors.New("Invalid latitude")
	}
	return Coordinates{lat, lg}, nil
}

// returns dist in meters
// unit suuported m, km
func parseDistance(distance, unit string) (float64, error) {
	d, err := strconv.ParseFloat(distance, 64)
	if err != nil {
		return 0, err
	}
	switch unit {
	case "m":
		return d, nil
	case "km":
		return d * 1000.0, nil
	default:
		return 0, errors.New("Unsupported unit length " + unit)
	}
}

const rEarth = 6372797.560856 // m
