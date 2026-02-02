package ascii


import (
	"fmt"
	"os"
)
func GenerateAsciiArt(text, banner string)(string,error){
	//this function takes a text and banner and return the ascii
	//check if text is empty
	filename := "banners/"+ banner+".txt"
	//check if banner file exists
	 if _, err := os.Stat(filename); os.IsNotExist(err) {
        // File doesn't exist
        return "", fmt.Errorf("Banner '%s' not found", banner)
    }
	 letterMap, err := RetrieveArt(filename)
    if err != nil {
        return "", fmt.Errorf("Failed to load banner: %v", err)
    }
	 result := RenderAsciiArt(text, letterMap)
    
    // Step 7: Return the ASCII art
    return result, nil
}