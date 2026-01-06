package csvparser

import (
	"encoding/csv"
	"io"
	"os"
	"MyGeneratorPrime/pirate"
)

func Parse(filePath string) ([]*pirate.Pirate, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ';' 

	var pirates []*pirate.Pirate
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		p, err := pirate.New(record[0], record[1], record[2])
		if err != nil {
			continue 
		}
		pirates = append(pirates, p)
	}

	return pirates, nil
}