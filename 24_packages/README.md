## How to start new go project

1. Below cmd will create go.mod file helps to manage package dependencies and metadata
```
go mod init <project_name or github url>
```

----

2. Below command ensures your go.mod file matches the source code in your module by adding missing dependencies and removing unnecessary ones. It also adds the necessary checksums to the `go.sum` file.
This cmd just work like `npm i` that helps to install missing dependencies 
The go mod tidy command ensures that the project's go.mod and go.sum files accurately reflect the actual dependencies used in the source code. 
```
go mod tidy
```

----

1. Below cmd used to retrieve or update specific dependencies, this command downloads the module and records its checksum in the `go.sum` file. Helps to add third party dependency like npm. 
```
go get <package_name>
```
example - `go get github.com/ttacon/chalk`
Search any package here - https://pkg.go.dev/

---

4. `go build, go test, or go run`: If these commands encounter an imported package that is not yet listed in go.mod and go.sum, the Go toolchain will automatically find, download, and add the necessary information (including checksums) to both files before proceeding with the build or test.

---

5. The Purpose of go.sum
```
The primary purpose of the go.sum file is security and reproducible builds. It stores the cryptographic checksums of every direct and indirect dependency (and their go.mod files) used in your project.
 - Integrity Verification
 - Trust and Security
```