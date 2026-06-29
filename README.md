# ASCII Art Web

## Description

A web application that converts text into ASCII art.
Choose between three banners: standard shadow and thinkertoy.

## Authors
- cabdou

## Usage
Run the server:
go run .

Open your browser:

localhost:8080

Type your text, choose a banner and click Generate !

## Implementation Details
Each character has a height of 8 lines in the banner file.
Position of each character: (ACII code - 32) * 9 + 1 
the result is displayed in the browser using HTML templates.