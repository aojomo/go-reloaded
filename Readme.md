# Go Reloaded 

## Description 

Go Reloaded is a text processing tool written in Go. The program reads a text file, performs several text transformations, and writes the modified text to another file. 
 
The tool can automatically: 
- Convert hexadecimal and binary numbers to decimal 
- Change letter casing 
- Correct punctuation spacing 
- Fix quotation formatting 
- Adjust the use of 'a' and 'an' 

## Features 

### 1. Hexadecimal Conversion 

Every "(hex)" converts the previous word from hexadecimal to decimal. 
Example: 
sample: 1E (hex) files were added 
result: 30 files were added 

### 2. Binary Conversion 

Every "(bin)" converts the previous word from binary to decimal. 
Example: 
sample: It has been 10 (bin) years 
result: It has been 2 years 

### 3. Uppercase Conversion 

"(up)" converts the previous word to uppercase. 
Example: 
sample: Ready, set, go (up) ! 
result: Ready, set, GO! 

### 4. Lowercase Conversion 

"(low)" converts the previous word to lowercase. 
Example: 
sample: I should stop SHOUTING (low) 
result: I should stop shouting 

### 5. Capitalization 

"(cap)" capitalizes the previous word. 
Example: 
sample: welcome to the brooklyn bridge (cap) 
result: welcome to the brooklyn Bridge 

### 6. Punctuation Formatting 

The punctuation marks . , ! ? : ; are placed correctly next to the previous word and spaced from the next word. 
Example: 
sample: I was sitting over there ,and then BAMM !! 
result: I was sitting over there, and then BAMM!! 

### 7. Quotation Formatting 

Words inside single quotation marks are formatted without spaces. 
Example: 
sample: I am exactly how they describe me: ' awesome ' 
result: I am exactly how they describe me: 'awesome' 

### 8. Article Correction 

Every instance of 'a' becomes 'an' if the next word begins with a vowel or 'h'. 
Example: 
sample: There is a amazing rock 
result: There is an amazing rock 

### Usage 

Run the program with: 
go run . sample.txt result.txt 
 
sample.txt: file containing the original text 
result.txt: file where the processed text will be saved 

### Example 

sample: 
Simply add 42 (hex) and 10 (bin) and you will see the result. 
 
result: 
Simply add 66 and 2 and you will see the result. 

### Technologies Used 

Go Programming Language 
Standard Go packages such as fmt, os, strings, strconv, and unicode. 

### Learning Objectives 

This project helps develop skills in: 
- Go file system API 
- String manipulation 
- Number base conversion 
- Text formatting algorithms 
