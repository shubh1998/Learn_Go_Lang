package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

// ─── CONCEPT 1: File Metadata (Stat) ────────────────────────────────────────
// os.Open opens a file for reading. f.Stat() returns an fs.FileInfo with
// metadata: name, size, permissions, modification time, and whether it's a dir.
func fileMetadata() {
	fmt.Println("\n── Concept 1: File Metadata (Stat) ──")
	f, err := os.Open("example.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	fileInfo, err := f.Stat()
	if err != nil {
		panic(err)
	}

	fmt.Println("File name:        ", fileInfo.Name())
	fmt.Println("Is directory:     ", fileInfo.IsDir())
	fmt.Println("File size (bytes):", fileInfo.Size())
	fmt.Println("Permissions:      ", fileInfo.Mode())
	fmt.Println("Last modified:    ", fileInfo.ModTime())
}

// ─── CONCEPT 2: Check If File Exists ────────────────────────────────────────
// os.Stat returns an error if the path doesn't exist. os.IsNotExist lets us
// distinguish "not found" from other errors safely.
func checkFileExists(path string) {
	fmt.Println("\n── Concept 2: Check If File Exists ──")
	_, err := os.Stat(path)
	if err == nil {
		fmt.Println(path, "→ exists")
	} else if errors.Is(err, os.ErrNotExist) {
		fmt.Println(path, "→ does NOT exist")
	} else {
		panic(err) // some other OS-level error
	}
}

// ─── CONCEPT 3: Read File with a Byte Buffer ────────────────────────────────
// f.Read(buf) fills the buffer up to len(buf) bytes and returns how many bytes
// were actually read. Useful when you want to control memory usage (chunked read).
func readFileWithBuffer() {
	fmt.Println("\n── Concept 3: Read File with Byte Buffer ──")
	f, err := os.Open("example.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	buf := make([]byte, 12) // read 12 bytes at a time
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		panic(err)
	}

	fmt.Printf("Bytes read: %d\n", n)
	for i := 0; i < n; i++ {
		fmt.Printf("  buf[%d] = %q\n", i, string(buf[i]))
	}
}

// ─── CONCEPT 4: Read Entire File at Once ────────────────────────────────────
// os.ReadFile is the simplest way to read an entire file into a []byte in one
// call — no need to open/close manually. Best for small files.
func readEntireFile() {
	fmt.Println("\n── Concept 4: Read Entire File at Once ──")
	data, err := os.ReadFile("example.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("File contents:", string(data))
}

// ─── CONCEPT 5: Read Directory ──────────────────────────────────────────────
// os.Open works on directories too. ReadDir(-1) returns all entries sorted by
// name. Each entry reports whether it is itself a directory.
func readDirectory() {
	fmt.Println("\n── Concept 5: Read Directory ──")
	dir, err := os.Open("../")
	if err != nil {
		panic(err)
	}
	defer dir.Close()

	entries, err := dir.ReadDir(-1) // -1 means return all entries
	if err != nil {
		panic(err)
	}

	for _, entry := range entries {
		fmt.Printf("  %-35s isDir=%v\n", entry.Name(), entry.IsDir())
	}
}

// ─── CONCEPT 6: Create and Write to a File ──────────────────────────────────
// os.Create creates or truncates a file. WriteString writes a UTF-8 string;
// Write writes raw bytes. Both return (n int, err error).
func createAndWriteFile() {
	fmt.Println("\n── Concept 6: Create and Write to a File ──")
	f, err := os.Create("example2.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	f.WriteString("hi go\n")
	f.WriteString("nice language\n")

	rawBytes := []byte("Hello Golang\n")
	f.Write(rawBytes)

	fmt.Println("File \"example2.txt\" created and written.")
}

// ─── CONCEPT 7: Append to an Existing File ──────────────────────────────────
// os.OpenFile gives full control over the open flags:
//
//	os.O_APPEND — write at end of file
//	os.O_WRONLY — open for write only
//	os.O_CREATE — create if not exists
//
// This is different from os.Create which always truncates the file.
func appendToFile() {
	fmt.Println("\n── Concept 7: Append to an Existing File ──")
	f, err := os.OpenFile("example2.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	f.WriteString("appended line\n")
	fmt.Println("Line appended to \"example2.txt\".")
}

// ─── CONCEPT 8: Stream Copy Between Files (bufio) ───────────────────────────
// bufio.NewReader/Writer wraps a file in a buffered I/O layer.
// Instead of a syscall per byte, data is buffered in memory and flushed in
// larger chunks — efficient for large files. writer.Flush() ensures the buffer
// is drained to disk before the function returns.
func streamCopyFile() {
	fmt.Println("\n── Concept 8: Stream Copy (bufio) ──")
	sourceFile, err := os.Open("example.txt")
	if err != nil {
		panic(err)
	}
	defer sourceFile.Close()

	destFile, err := os.Create("example_copy.txt")
	if err != nil {
		panic(err)
	}
	defer destFile.Close()

	reader := bufio.NewReader(sourceFile)
	writer := bufio.NewWriter(destFile)

	for {
		b, err := reader.ReadByte()
		if err != nil {
			if err == io.EOF {
				break // done — all bytes read
			}
			panic(err)
		}

		if e := writer.WriteByte(b); e != nil {
			panic(e)
		}
	}

	writer.Flush() // flush remaining buffered bytes to disk
	fmt.Println("\"example.txt\" copied to \"example_copy.txt\" successfully.")
}

// ─── CONCEPT 9: Read File Line by Line (bufio.Scanner) ──────────────────────
// bufio.Scanner provides a convenient way to read text files line by line
// without loading the whole file into memory. Ideal for log files or CSVs.
func readFileLineByLine() {
	fmt.Println("\n── Concept 9: Read File Line by Line (bufio.Scanner) ──")
	f, err := os.Open("example2.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	lineNum := 1
	for scanner.Scan() {
		fmt.Printf("  Line %d: %s\n", lineNum, scanner.Text())
		lineNum++
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}

// ─── CONCEPT 10: Replace Content of a File ────────────────────────────────────
// os.OpenFile with os.O_TRUNC truncates (clears) the file to zero length on open,
// then we write fresh content. This is different from append — existing data is
// fully replaced. os.O_RDWR allows both reading and writing if needed later.
func replaceFileContent() {
	fmt.Println("\n── Concept 10: Replace Content of a File ──")
	f, err := os.OpenFile("example.txt", os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	f.WriteString("replaced 'hello golang' to 'hello world'  1\n")
	fmt.Println("Content of \"example.txt\" replaced successfully.")
}

// ─── CONCEPT 11: Delete a File ──────────────────────────────────────────────
// os.Remove deletes a single file or an empty directory.
// For non-empty directories, use os.RemoveAll.
func deleteFile(path string) {
	fmt.Println("\n── Concept 11: Delete a File ──")
	err := os.Remove(path)
	if err != nil {
		panic(err)
	}
	fmt.Printf("\"%s\" deleted successfully.\n", path)
}

// ─── main ────────────────────────────────────────────────────────────────────
func main() {
	fileMetadata()                 // 1. read file metadata via Stat()
	checkFileExists("example.txt") // 2. check file exists
	checkFileExists("ghost.txt")   // 2. check file does NOT exist
	readFileWithBuffer()           // 3. chunked read with byte buffer
	readEntireFile()               // 4. read whole file at once
	readDirectory()                // 5. list directory contents
	createAndWriteFile()           // 6. create file + write strings & bytes
	appendToFile()                 // 7. append to existing file with OpenFile flags
	streamCopyFile()               // 8. buffered stream copy between two files
	readFileLineByLine()           // 9. read file line by line with Scanner
	replaceFileContent()           // 10. replace (overwrite) file content with O_TRUNC
	deleteFile("example2.txt")     // 11. delete a file
	deleteFile("example_copy.txt") // 11. delete the copy too
}
