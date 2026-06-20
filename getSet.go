package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"sync"
)

var (
	mutex sync.RWMutex
)

// preRequiste is to make a CSV file to hold the data of map after the program got terminated

func cacheUtil(mpp *map[KEY]VALUE) {

	// open the csv file in append and readWrite mode
	db, err := os.OpenFile("D:\\BTECH\\INTERN_BUSY\\Projects\\CacheUtility\\db.csv", os.O_RDWR, 0644)

	if err != nil {
		fmt.Println("error in db reading:", err)
		return
	}

	dbInfo, _ := db.Stat() // collect info about the file (Size particularly)

	Scanner := bufio.NewScanner(os.Stdin) // decalre a Scanner to scan Inputs from terminal

	// checking File size
	if dbInfo.Size() != 0 {
		// filesize is non zero

		// create a CSV reader on file
		csvReader := csv.NewReader(db)
		fmt.Println("\nHIT 'P' to enter persistent mode or 'C' to clear cache")

		// using the scanner for scanninf input either P or C
		Scanner.Scan()

		ch := strings.TrimSpace(Scanner.Text())

		switch ch { // switch on the basis of input if P then load file data in MPP otherwise Truncate file on C
		case "P":
			fmt.Println("Retriving Prior data")
			dbData, _ := csvReader.ReadAll()

			for _, row := range dbData {
				(*mpp)[row[0]] = row[1]
			}

		case "C":

			err2 := db.Truncate(0) // clear data

			if err2 != nil {
				fmt.Println("Error while clearing the cache", err)
			}
			fmt.Println("Clearing Cache")

		default:
			fmt.Println("invalid input... retry")
		}

	}
	db.Close() // close the file

	// reopening file here Because if user hit C then the file is closed already
	dbReopen, err := os.OpenFile("D:\\BTECH\\INTERN_BUSY\\Projects\\CacheUtility\\db.csv", os.O_APPEND|os.O_RDWR, 0644)

	if err != nil {
		fmt.Println("error in db reading:", err)
		return
	}

	defer dbReopen.Close()

	fmt.Println("\nUse this format to GET, SET or COMPACT data in cache: SET <KEY> <VALUE> or GET <KEY> or COMPACT or EXIT to exit the cache")

	for {
		fmt.Print("\n->")

		// scan for input , if null then break loop
		if !Scanner.Scan() { // this line is responsible for reading all SET GET request
			break
		}
		if err := Scanner.Err(); err != nil {
			fmt.Println("error while scaning")
			continue //restart the loop
		}

		args := strings.Fields(Scanner.Text()) // extract args from the input
		if len(args) == 0 {
			fmt.Println("Enter something then hit enter")
			continue
		}

		switch args[0] { // switch on the baais of args
		case "SET":
			if len(args) != 3 {
				fmt.Println("format to set value is SET <KEY> <VALUE>")
				continue
			}
			recordWriter := csv.NewWriter(dbReopen) // create a writer to write new record in File
			newRow := []string{args[1], args[2]}

			mutex.Lock()
			(*mpp)[args[1]] = args[2]
			err := recordWriter.Write(newRow)
			recordWriter.Flush()
			mutex.Unlock()

			if err != nil {
				fmt.Println("error while writing")
				return
			}
			fmt.Println("Value Setted")

		case "GET":
			mutex.RLock()
			val, ok := (*mpp)[args[1]]
			mutex.RUnlock()
			if !ok {
				fmt.Println("Key dont exists :( ")
				continue
			}
			fmt.Printf("key: %v Value: %v", args[1], val)

		case "COMPACT":

			mutex.Lock()
			err := dbReopen.Close() // Closing the append handle before truncating
			if err != nil {
				mutex.Unlock()
				fmt.Println("error closing db:", err)
				continue
			}
			// Reopening file specifically for truncation (notice we used the same dbReopen varible here)
			// because even after closing the file the varible remains (as it only storing the pointer to the file)

			dbReopen, err = os.OpenFile(
				"D:\\BTECH\\INTERN_BUSY\\Projects\\CacheUtility\\db.csv",
				os.O_RDWR|os.O_TRUNC,
				0644,
			)

			if err != nil {
				mutex.Unlock()
				fmt.Println("error opening db for compact:", err)
				continue
			}

			recordWriter := csv.NewWriter(dbReopen)
			for key, value := range *mpp {

				row := []string{
					fmt.Sprint(key),
					fmt.Sprint(value),
				}

				err := recordWriter.Write(row)
				if err != nil {
					mutex.Unlock()
					fmt.Println("error while compact writing:", err)
					dbReopen.Close()
					continue
				}
			}

			recordWriter.Flush()

			// Close compact handle
			dbReopen.Close()

			// Reopen in append mode for normal SET operations
			dbReopen, err = os.OpenFile(
				"D:\\BTECH\\INTERN_BUSY\\Projects\\CacheUtility\\db.csv",
				os.O_APPEND|os.O_RDWR,
				0644,
			)

			mutex.Unlock()

			if err != nil {
				fmt.Println("error reopening db:", err)
				return
			}

			fmt.Println("Compaction done")

		case "EXIT":
			fmt.Println("Saving and exiting")
			return

		default:
			fmt.Println("Invalid inputs... retry")

		}
	}

}
