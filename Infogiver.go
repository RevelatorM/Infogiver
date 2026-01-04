package main

import (
	"fmt"
)

// ===============
type Game struct {
	gName     string
	dRelease  string
	Developer string
	Publisher string
}

// ===============
func main() {
	fmt.Printf("Write yes if you want to start or close to exit: \n")
	var pStart string
	// ===============
	for {
		fmt.Scan(&pStart)
		fmt.Printf("Write game`s name or close to exit \n")
		if pStart == "yes" || pStart == "y" || pStart == "1" {
			fmt.Println("Write the name: ")
		} else {
			break
		}
		// ===============
		var enter string
		fmt.Scan(&enter)
		// ===============
		var bf3 Game
		bf3.gName = "Battlefield3\n"
		bf3.dRelease = "28th October 2011\n"
		bf3.Developer = "DICE\n"
		bf3.Publisher = "EA\n"
		// ===============
		var bf4 Game
		bf4.gName = "Battlefield4\n"
		bf4.dRelease = "29th October 2013\n"
		bf4.Developer = "DICE\n"
		bf4.Publisher = "EA\n"
		// ===============
		var bfbc2 Game
		bfbc2.gName = "Battlefield Bad Company 2\n"
		bfbc2.dRelease = "2nd March 2010\n"
		bfbc2.Developer = "DICE\n"
		bfbc2.Publisher = "EA\n"
		// ===============
		var currentGame *Game
		// ===============
		if enter == "bf3" || enter == "Battlefield3" {
			currentGame = &bf3 //& - pointer
			fmt.Print(bf3.gName)
			fmt.Print(bf3.dRelease)
		} else if enter == "bf4" || enter == "Battlefield4" {
			currentGame = &bf4
			fmt.Print(bf4.gName)
			fmt.Print(bf4.dRelease)
		} else if enter == "bfbc2" || enter == "Battlefield Bad Company 2" {
			currentGame = &bfbc2
			fmt.Print(bfbc2.gName)
			fmt.Print(bfbc2.dRelease)
		}
		// ===============
		fmt.Printf("Would you like more information?\n")
		// ===============
		var minfo string
		fmt.Scan(&minfo)
		// ===============
		if minfo == "Yes" || minfo == "yes" {
			if currentGame != nil {
				fmt.Print(currentGame.gName)
				fmt.Print(currentGame.dRelease)
				fmt.Print(currentGame.Developer)
				fmt.Print(currentGame.Publisher)
			}
		}
		// ===============
		fmt.Printf("Close?: \n")

		var closeApp string
		fmt.Scan(&closeApp)

		if closeApp == "yes" || closeApp == "Yes" {
			break
		} else {
			fmt.Printf("Write game`s name or close to exit \n")
			fmt.Scan(&enter)
		}
		// ===============
	}
	// ===============
}
