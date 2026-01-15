package main

import (
	"encoding/json"
	"fmt"
	"github.com/twpayne/go-kml/v3"
	"os"
	"sync"
)

type Location struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lon"`
}

const (
	jsonfile = "locations.json"
	kmlfile  = "locations.kml"
)

func generateKML() error {
	jsondata, err := os.ReadFile(jsonfile)
	if err != nil {
		fmt.Println("couldn't read the file.")
		return err
	}
	var locations []Location
	json.Unmarshal(jsondata, &locations)
	var pins []kml.Element
	for _, location := range locations {
		pm := kml.Placemark(
			kml.Name(location.Name),
			kml.Point(
				kml.Coordinates(
					kml.Coordinate{Lat: location.Latitude, Lon: location.Longitude},
				),
			),
		)
		pins = append(pins, pm)
	}
	k := kml.KML(
		kml.Document(
			pins...,
		),
	)
	f, err := os.Create(kmlfile)
	if err != nil {
		fmt.Println("Error creating kml file.")
		return err
	}
	defer f.Close()
	return k.WriteIndent(f, "", " ")
}
func readJSON() ([]Location, error) {
	var locations []Location
	filedata, err := os.ReadFile(jsonfile)
	if err == nil {
		err := json.Unmarshal(filedata, &locations)

		if err != nil {
			return nil, fmt.Errorf("error parsing json file: %w", err)
		}

	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return locations, nil
}
func writeJSON(data []Location) error {
	datasjson, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		return fmt.Errorf("location data was malformed. could not encode as JSON")
	}
	err = os.WriteFile(jsonfile, datasjson, 0664)
	if err != nil {
		return fmt.Errorf("Error while writing JSON file: %w\n", err)
	}
	return nil
}

func main() {
	var wg sync.WaitGroup
	var locations []Location
	channel := make(chan []Location, 5)
	wg.Add(1)

	go func(channel chan []Location) {
		defer wg.Done()
		locations = outputUserInput(channel)
	}(channel)

	wg.Add(1)
	go func(channel chan []Location) {
		defer wg.Done()
		ReadUserInput(channel)
	}(channel)

	locationsFromJSON, err := readJSON()
	if err != nil {
		fmt.Println(err)
		return
	}

	wg.Wait()
	locationsFromJSON = append(locationsFromJSON, locations...)
	err = writeJSON(locationsFromJSON)
	if err != nil {
		fmt.Println(err)
		return
	}
	err = generateKML()
	if err != nil {
		fmt.Println(err)
		return
	}
}
