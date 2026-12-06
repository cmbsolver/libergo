package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const base = 59

func base59DigitValue(r string) (int, bool) {
	switch r {
	case "00":
		return 0, true
	case "01":
		return 1, true
	case "02":
		return 2, true
	case "03":
		return 3, true
	case "04":
		return 4, true
	case "05":
		return 5, true
	case "06":
		return 6, true
	case "07":
		return 7, true
	case "08":
		return 8, true
	case "09":
		return 9, true
	case "0A":
		return 10, true
	case "0B":
		return 11, true
	case "0C":
		return 12, true
	case "0D":
		return 13, true
	case "0E":
		return 14, true
	case "0F":
		return 15, true
	case "0G":
		return 16, true
	case "0H":
		return 17, true
	case "0I":
		return 18, true
	case "0J":
		return 19, true
	case "0K":
		return 20, true
	case "0L":
		return 21, true
	case "0M":
		return 22, true
	case "0N":
		return 23, true
	case "0O":
		return 24, true
	case "0P":
		return 25, true
	case "0Q":
		return 26, true
	case "0R":
		return 27, true
	case "0S":
		return 28, true
	case "0T":
		return 29, true
	case "0U":
		return 30, true
	case "0V":
		return 31, true
	case "0W":
		return 32, true
	case "0X":
		return 33, true
	case "0Y":
		return 34, true
	case "0Z":
		return 35, true
	case "0a":
		return 36, true
	case "0b":
		return 37, true
	case "0c":
		return 38, true
	case "0d":
		return 39, true
	case "0e":
		return 40, true
	case "0g":
		return 41, true
	case "0h":
		return 42, true
	case "0i":
		return 43, true
	case "0j":
		return 44, true
	case "0k":
		return 45, true
	case "0l":
		return 46, true
	case "0m":
		return 47, true
	case "0n":
		return 48, true
	case "0o":
		return 49, true
	case "0p":
		return 50, true
	case "0q":
		return 51, true
	case "0r":
		return 52, true
	case "0s":
		return 53, true
	case "0t":
		return 54, true
	case "0u":
		return 55, true
	case "0v":
		return 56, true
	case "0w":
		return 57, true
	case "0x":
		return 58, true
	case "10":
		return 59, true
	case "11":
		return 60, true
	case "12":
		return 61, true
	case "13":
		return 62, true
	case "14":
		return 63, true
	case "15":
		return 64, true
	case "16":
		return 65, true
	case "17":
		return 66, true
	case "18":
		return 67, true
	case "19":
		return 68, true
	case "1A":
		return 69, true
	case "1B":
		return 70, true
	case "1C":
		return 71, true
	case "1D":
		return 72, true
	case "1E":
		return 73, true
	case "1F":
		return 74, true
	case "1G":
		return 75, true
	case "1H":
		return 76, true
	case "1I":
		return 77, true
	case "1J":
		return 78, true
	case "1K":
		return 79, true
	case "1L":
		return 80, true
	case "1M":
		return 81, true
	case "1N":
		return 82, true
	case "1O":
		return 83, true
	case "1P":
		return 84, true
	case "1Q":
		return 85, true
	case "1R":
		return 86, true
	case "1S":
		return 87, true
	case "1T":
		return 88, true
	case "1U":
		return 89, true
	case "1V":
		return 90, true
	case "1W":
		return 91, true
	case "1X":
		return 92, true
	case "1Y":
		return 93, true
	case "1Z":
		return 94, true
	case "1a":
		return 95, true
	case "1b":
		return 96, true
	case "1c":
		return 97, true
	case "1d":
		return 98, true
	case "1e":
		return 99, true
	case "1g":
		return 100, true
	case "1h":
		return 101, true
	case "1i":
		return 102, true
	case "1j":
		return 103, true
	case "1k":
		return 104, true
	case "1l":
		return 105, true
	case "1m":
		return 106, true
	case "1n":
		return 107, true
	case "1o":
		return 108, true
	case "1p":
		return 109, true
	case "1q":
		return 110, true
	case "1r":
		return 111, true
	case "1s":
		return 112, true
	case "1t":
		return 113, true
	case "1u":
		return 114, true
	case "1v":
		return 115, true
	case "1w":
		return 116, true
	case "1x":
		return 117, true
	case "20":
		return 118, true
	case "21":
		return 119, true
	case "22":
		return 120, true
	case "23":
		return 121, true
	case "24":
		return 122, true
	case "25":
		return 123, true
	case "26":
		return 124, true
	case "27":
		return 125, true
	case "28":
		return 126, true
	case "29":
		return 127, true
	case "2A":
		return 128, true
	case "2B":
		return 129, true
	case "2C":
		return 130, true
	case "2D":
		return 131, true
	case "2E":
		return 132, true
	case "2F":
		return 133, true
	case "2G":
		return 134, true
	case "2H":
		return 135, true
	case "2I":
		return 136, true
	case "2J":
		return 137, true
	case "2K":
		return 138, true
	case "2L":
		return 139, true
	case "2M":
		return 140, true
	case "2N":
		return 141, true
	case "2O":
		return 142, true
	case "2P":
		return 143, true
	case "2Q":
		return 144, true
	case "2R":
		return 145, true
	case "2S":
		return 146, true
	case "2T":
		return 147, true
	case "2U":
		return 148, true
	case "2V":
		return 149, true
	case "2W":
		return 150, true
	case "2X":
		return 151, true
	case "2Y":
		return 152, true
	case "2Z":
		return 153, true
	case "2a":
		return 154, true
	case "2b":
		return 155, true
	case "2c":
		return 156, true
	case "2d":
		return 157, true
	case "2e":
		return 158, true
	case "2g":
		return 159, true
	case "2h":
		return 160, true
	case "2i":
		return 161, true
	case "2j":
		return 162, true
	case "2k":
		return 163, true
	case "2l":
		return 164, true
	case "2m":
		return 165, true
	case "2n":
		return 166, true
	case "2o":
		return 167, true
	case "2p":
		return 168, true
	case "2q":
		return 169, true
	case "2r":
		return 170, true
	case "2s":
		return 171, true
	case "2t":
		return 172, true
	case "2u":
		return 173, true
	case "2v":
		return 174, true
	case "2w":
		return 175, true
	case "2x":
		return 176, true
	case "30":
		return 177, true
	case "31":
		return 178, true
	case "32":
		return 179, true
	case "33":
		return 180, true
	case "34":
		return 181, true
	case "35":
		return 182, true
	case "36":
		return 183, true
	case "37":
		return 184, true
	case "38":
		return 185, true
	case "39":
		return 186, true
	case "3A":
		return 187, true
	case "3B":
		return 188, true
	case "3C":
		return 189, true
	case "3D":
		return 190, true
	case "3E":
		return 191, true
	case "3F":
		return 192, true
	case "3G":
		return 193, true
	case "3H":
		return 194, true
	case "3I":
		return 195, true
	case "3J":
		return 196, true
	case "3K":
		return 197, true
	case "3L":
		return 198, true
	case "3M":
		return 199, true
	case "3N":
		return 200, true
	case "3O":
		return 201, true
	case "3P":
		return 202, true
	case "3Q":
		return 203, true
	case "3R":
		return 204, true
	case "3S":
		return 205, true
	case "3T":
		return 206, true
	case "3U":
		return 207, true
	case "3V":
		return 208, true
	case "3W":
		return 209, true
	case "3X":
		return 210, true
	case "3Y":
		return 211, true
	case "3Z":
		return 212, true
	case "3a":
		return 213, true
	case "3b":
		return 214, true
	case "3c":
		return 215, true
	case "3d":
		return 216, true
	case "3e":
		return 217, true
	case "3g":
		return 218, true
	case "3h":
		return 219, true
	case "3i":
		return 220, true
	case "3j":
		return 221, true
	case "3k":
		return 222, true
	case "3l":
		return 223, true
	case "3m":
		return 224, true
	case "3n":
		return 225, true
	case "3o":
		return 226, true
	case "3p":
		return 227, true
	case "3q":
		return 228, true
	case "3r":
		return 229, true
	case "3s":
		return 230, true
	case "3t":
		return 231, true
	case "3u":
		return 232, true
	case "3v":
		return 233, true
	case "3w":
		return 234, true
	case "3x":
		return 235, true
	case "40":
		return 236, true
	case "41":
		return 237, true
	case "42":
		return 238, true
	case "43":
		return 239, true
	case "44":
		return 240, true
	case "45":
		return 241, true
	case "46":
		return 242, true
	case "47":
		return 243, true
	case "48":
		return 244, true
	case "49":
		return 245, true
	case "4A":
		return 246, true
	case "4B":
		return 247, true
	case "4C":
		return 248, true
	case "4D":
		return 249, true
	case "4E":
		return 250, true
	case "4F":
		return 251, true
	case "4G":
		return 252, true
	case "4H":
		return 253, true
	case "4I":
		return 254, true
	case "4J":
		return 255, true
	}

	return 0, false
}

func parseBase59Byte(token string) (int, error) {
	index, ok := base59DigitValue(token)
	if !ok {
		return 0, fmt.Errorf("invalid base59 digit %q", token)
	}

	if index > 255 {
		return 0, fmt.Errorf("value out of byte range: %d", index)
	}

	return index, nil
}

func main() {
	inputPath := flag.String("in", "../base60/base60numbers.txt", "Path to input file containing base59 tokens")
	outputPath := flag.String("out", "../base60/base10number.txt", "Path to output file for decimal byte values")
	flag.Parse()

	inFile, err := os.Open(*inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening input file %q: %v\n", *inputPath, err)
		os.Exit(1)
	}
	defer inFile.Close()

	outFile, err := os.Create(*outputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating output file %q: %v\n", *outputPath, err)
		os.Exit(1)
	}
	defer outFile.Close()

	scanner := bufio.NewScanner(inFile)
	writer := bufio.NewWriter(outFile)
	defer writer.Flush()

	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 8 {
			fmt.Fprintf(os.Stderr, "line %d: expected 8 values, got %d\n", lineNumber, len(fields))
			os.Exit(1)
		}

		outValues := make([]string, 0, len(fields))
		for _, token := range fields {
			v, parseErr := parseBase59Byte(token)
			if parseErr != nil {
				fmt.Fprintf(os.Stderr, "line %d: invalid token %q: %v\n", lineNumber, token, parseErr)
				os.Exit(1)
			}
			outValues = append(outValues, strconv.Itoa(v))
		}

		if _, writeErr := writer.WriteString(strings.Join(outValues, " ") + "\n"); writeErr != nil {
			fmt.Fprintf(os.Stderr, "error writing output file %q: %v\n", *outputPath, writeErr)
			os.Exit(1)
		}
	}

	if err = scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error reading input file %q: %v\n", *inputPath, err)
		os.Exit(1)
	}
}
