package main

import (
    "fmt"
    "sort"
)

func main() {
    // Define a struct to hold word and length
    type WordLen struct {
        Word string
        Len  int
    }

    // Create a slice of structs
    words := []WordLen{
        {"hello", 5},
        {"go", 2},
        {"world", 5},
        {"code", 4},
    }

    // Sort by length (descending)
    sort.Slice(words, func(i, j int) bool {
        return words[i].Len > words[j].Len
    })

    // Print sorted results
    fmt.Println("Sorted by length:")
    for _, wl := range words {
        fmt.Printf("%s: %d\n", wl.Word, wl.Len)
    }
}