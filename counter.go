package main
// importing all the necessary libraries required 
import (
	"fmt"
	"os" 
	"strings"
	"sort"

)
// main function
func main(){
	// this reads the files
	data, err := os.ReadFile("/home/kabbit7100/code/project/go/word-counter/basics/file.txt")
	if err != nil{
		fmt.Println("Error in reading" , err )
		return
	}


	//convert to string and split to words 
	text := string(data)
	words := strings.Fields(strings.ToLower(text))

	//count the word frequencies
	wordCount := make(map[string]int)
	for _, word := range words{
		word = strings.Trim(word ,".,;!)(%$ ^ ?")
		if word == ""{
			continue
		}
		wordCount[word] ++ 
	}

	// convert map to slice of structs for sorting 
	type wordFreq struct {
		Word string 
		Count int 
	}
    var freqs []wordFreq
    for word, count := range wordCount {
        freqs = append(freqs, wordFreq{word, count})
    }


	//sort by count( descending) , then alphabettically 
	sort.Slice( freqs , func( i , j int) bool {
		if freqs[i].Count == freqs[j].Count{
			return freqs[i].Word < freqs[j].Word
				}
				return freqs[i].Count > freqs[j].Count 
	})

			// print to 5 words
    fmt.Println("Top 5 words are:")
	n := 5
	if len(freqs) < 5 {
		n = len(freqs)
	}
	for i := 0; i < n; i++ {
		fmt.Printf("%s : %d \n", freqs[i].Word, freqs[i].Count)
	}
}
