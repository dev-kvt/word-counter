# File Word Counter in Go

A simple Go program that reads a text file (`input.txt`), counts word frequencies (case-insensitive, ignoring punctuation), and prints the top 5 most frequent words, sorted by count and alphabetically.

## Features
- Reads text from `input.txt`.
- Counts words, ignoring case and punctuation (e.g., `Hello!` = `hello`).
- Sorts results by frequency (descending) and alphabetically for ties.
- Outputs top 5 words (e.g., `hello: 2, world: 2`).

## How to Run
1. **Install Go**: Ensure Go is installed (`go version`).
2. **Create `input.txt`**:
   ```bash
   echo "Hello world! Hello Go programming." > input.txt


   ![alt text](image.png)