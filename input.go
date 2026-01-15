package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func outputUserInput(channel chan []Location) []Location {
	locations := <-channel
	fmt.Println("Recieved: ")
	fmt.Println(locations)
	return locations
}

func readString(reader *bufio.Reader, prompt string) string {
	for {
		fmt.Println(prompt)
		line, err := reader.ReadString('\n')
		if err == nil {
			return strings.TrimSpace(line)
		}
	}
}

func readFloat(reader *bufio.Reader, prompt string) float64 {
	for {
		fmt.Println(prompt)
		line, err := reader.ReadString('\n')
		if err != nil {
			continue
		}
		line = strings.TrimSpace(line)
		val, err := strconv.ParseFloat(line, 64)
		if err == nil {
			return val
		} else {
			fmt.Println(err)
			fmt.Println("Input a valid decimal value.")
		}
	}
}

func ReadUserInput(channel chan []Location) {

	var locations []Location
	reader := bufio.NewReader(os.Stdin)
	for {
		location := readString(reader, "input a name for the pin: ")
		latitude := readFloat(reader, "input the location's latitude: ")
		longitude := readFloat(reader, "input the location's longitude: ")
		newLoc := Location{
			Name:      location,
			Latitude:  latitude,
			Longitude: longitude,
		}

		locations = append(locations, newLoc)
		decision := readString(reader, "Continue? (y/n)")
		if decision == "n" {
			break
		}
	}
	channel <- locations
}
