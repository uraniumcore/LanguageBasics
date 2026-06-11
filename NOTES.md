# Introduction to Go (Golang)

Go (often called **Golang**) is a programming language developed by Google. It was designed to be **simple, fast, reliable, and suitable for large-scale software systems**.

---

# 1. Why Use Go?

Go became popular because it combines the simplicity of scripting languages with the performance of compiled languages.

## Advantages

### Simplicity

The language has a small feature set compared to languages like C++, Java, or Rust.

Example:

```go
if age >= 18 {
    fmt.Println("Adult")
}
```

No complicated syntax, no inheritance hierarchies, and very few keywords.

---

### Fast Compilation

Go compiles extremely quickly.

This is important when working on large projects because developers spend less time waiting for builds.

---

### High Performance

Go is compiled directly to machine code.

Performance is often comparable to C/C++ for many backend applications.

---

### Built-in Concurrency

Go makes concurrent programming much easier through **goroutines** and **channels**.

Example:

```go
go sayHello()
```

This starts a lightweight concurrent task.

Concurrency is one of Go's biggest strengths.

---

### Great Standard Library

The standard library includes packages for:

* HTTP servers
* JSON
* File handling
* Cryptography
* Testing
* Networking

You can build production systems without many external dependencies.

---

### Cross Platform

Compile for different operating systems:

```bash
GOOS=linux GOARCH=amd64 go build
```

You can build Windows binaries from Linux and vice versa.

---

### Common Use Cases

Many well-known systems are written in Go:

* Google infrastructure tools
* Docker
* Kubernetes
* HashiCorp tools
* Cloud services
* APIs
* Microservices
* DevOps tools
* Networking software

---

# 2. History of Go

## Origins

Go was created at Google in 2007.

The main creators were:

* Robert Griesemer
* Rob Pike
* Ken Thompson

At the time, Google had very large codebases and slow build times.

They wanted a language that was:

* Fast like C
* Productive like Python
* Safe for large teams
* Easy to maintain

---

## Public Release

Go was announced publicly in 2009.

Version 1.0 was released in 2012.

One important promise:

> Go 1 code should continue working with future Go 1 releases.

This compatibility promise greatly helped adoption.

---

## Growth

During the 2010s, Go became a major language for:

* Cloud computing
* Containers
* Infrastructure software
* Distributed systems

Its popularity grew alongside Docker and Kubernetes.

---

# 3. Setting Up the Environment

## Step 1: Install Go

Download Go from:

[Go Downloads](https://go.dev/dl/?utm_source=chatgpt.com)

Install it using the package for your operating system.

---

## Step 2: Verify Installation

Open a terminal and run:

```bash
go version
```

Example output:

```text
go version go1.25.0 linux/amd64
```

(Your version may differ.)

---

## Step 3: Check Go Environment

```bash
go env
```

This prints Go-related environment settings.

Example:

```bash
GOROOT=/usr/local/go
GOPATH=/home/user/go
```

---

## Modern Workspace Layout

Before Go modules:

```text
GOPATH/
├── src/
├── pkg/
└── bin/
```

Today, Go modules are the standard approach.

You can create projects anywhere:

```text
projects/
└── hello-go/
```

---

# 4. Hello World in Go

Create a file:

```text
main.go
```

Contents:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

---

## Understanding the Code

### Package Declaration

```go
package main
```

Every Go file belongs to a package.

`main` means this package can produce an executable program.

---

### Importing Packages

```go
import "fmt"
```

`fmt` provides formatting and printing functions.

---

### Main Function

```go
func main()
```

Execution starts here.

---

### Printing Output

```go
fmt.Println("Hello, World!")
```

Prints text to the console.

---

## Running the Program

```bash
go run main.go
```

Output:

```text
Hello, World!
```

---

## Building an Executable

```bash
go build
```

This produces a binary.

Run it:

```bash
./hello-go
```

(or `hello-go.exe` on Windows)

---

# 5. The `go` Command

The `go` command is the primary tool for building and managing Go projects.

---

## `go version`

Show installed version:

```bash
go version
```

---

## `go env`

Display environment information:

```bash
go env
```

---

## `go run`

Compile and run immediately:

```bash
go run main.go
```

Useful during development.

---

## `go build`

Compile code:

```bash
go build
```

Compile a specific file:

```bash
go build main.go
```

---

## `go test`

Run tests:

```bash
go test
```

Run all tests recursively:

```bash
go test ./...
```

---

## `go fmt`

Format source code:

```bash
go fmt
```

Go developers heavily rely on automatic formatting.

---

## `go mod init`

Create a module:

```bash
go mod init github.com/arno/hello
```

Creates:

```text
go.mod
```

Example:

```go
module github.com/arno/hello

go 1.25
```

---

## `go get`

Add dependencies:

```bash
go get github.com/gin-gonic/gin
```

---

## `go mod tidy`

Clean dependencies:

```bash
go mod tidy
```

Removes unused dependencies and adds missing ones.

---

## `go doc`

View documentation:

```bash
go doc fmt
```

Or:

```bash
go doc fmt.Println
```

---

# A Typical Go Workflow

Create a project:

```bash
mkdir hello-go
cd hello-go
```

Initialize a module:

```bash
go mod init hello-go
```

Create `main.go`:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

Run:

```bash
go run .
```

Build:

```bash
go build
```

Format:

```bash
go fmt
```

Test:

```bash
go test
```

---

# What Makes Go Different?

Some notable design choices:

* No classes
* No inheritance
* No exceptions (uses explicit error handling)
* Fast compilation
* Built-in concurrency
* Garbage collection
* Strong static typing
* Excellent tooling

Example error handling:

```go
file, err := os.Open("data.txt")
if err != nil {
    return err
}
```

Go encourages developers to handle errors explicitly rather than using exceptions.

---

# 1. Variables & Constants

## Variables with `var`

The traditional way to declare variables:

```go
var name string = "Arno"
var age int = 20
```

Go can infer the type:

```go
var name = "Arno"
var age = 20
```

---

## Short Declaration `:=`

Inside functions, you can use:

```go
name := "Arno"
age := 20
```

Equivalent to:

```go
var name string = "Arno"
var age int = 20
```

### Rules

* Only inside functions
* Must declare at least one new variable

Valid:

```go
name := "Arno"
name, age := "Bob", 25
```

Invalid:

```go
var name string

name := "Bob" // compile error
```

because `name` already exists.

---

## When to Use `var` vs `:=`

### Use `:=`

Most local variables:

```go
count := 10
```

### Use `var`

When:

* Declaring package-level variables
* You need a specific type
* You want the zero value

```go
var count int
```

---

# Zero Values

Every variable gets a default value if not initialized.

```go
var i int
var f float64
var b bool
var s string
```

Values:

| Type    | Zero Value |
| ------- | ---------- |
| int     | 0          |
| float64 | 0.0        |
| bool    | false      |
| string  | ""         |
| pointer | nil        |
| slice   | nil        |
| map     | nil        |

Example:

```go
var name string

fmt.Println(name)
```

Output:

```text
```

(empty string)

---

# Constants

Constants cannot be changed.

```go
const Pi = 3.14159
```

```go
const AppName string = "MyApp"
```

Invalid:

```go
const Pi = 3.14

Pi = 5
```

Compile error.

---

## Constant Groups

```go
const (
    Host = "localhost"
    Port = 8080
)
```

---

# `iota`

`iota` is a counter used inside constant blocks.

```go
const (
    A = iota
    B
    C
)
```

Values:

```text
A = 0
B = 1
C = 2
```

---

Useful for enums:

```go
const (
    Pending = iota
    Running
    Finished
)
```

Result:

```text
Pending  = 0
Running  = 1
Finished = 2
```

---

Custom increments:

```go
const (
    KB = 1 << (10 * iota)
    MB
    GB
)
```

Values:

```text
KB = 1024
MB = 1048576
GB = 1073741824
```

---

# Scope

A variable is only visible within its scope.

```go
func main() {
    x := 10

    fmt.Println(x)
}
```

Valid.

```go
func main() {
    x := 10
}

fmt.Println(x)
```

Invalid.

---

## Block Scope

```go
func main() {
    x := 10

    {
        y := 20
        fmt.Println(x)
        fmt.Println(y)
    }

    fmt.Println(x)
}
```

Valid.

```go
fmt.Println(y)
```

Invalid outside the block.

---

# Shadowing

An inner variable can hide an outer variable.

```go
func main() {
    x := 10

    {
        x := 20
        fmt.Println(x)
    }

    fmt.Println(x)
}
```

Output:

```text
20
10
```

The inner `x` shadows the outer one.

---

Avoid accidental shadowing:

```go
err := doSomething()

if err != nil {
    err := doSomethingElse() // shadowing
}
```

This can introduce bugs.

---

# 2. Data Types

---

# Integers

## Signed Integers

Can hold positive and negative values.

```go
int8
int16
int32
int64
```

Example:

```go
var age int32 = 25
```

Range of `int8`:

```text
-128 to 127
```

---

## Unsigned Integers

Only non-negative values.

```go
uint8
uint16
uint32
uint64
```

Example:

```go
var score uint32 = 100
```

---

## `int` and `uint`

Most common.

```go
var count int = 100
```

Size depends on architecture:

* 32-bit systems → 32 bits
* 64-bit systems → 64 bits

---

## Byte

Alias for:

```go
type byte = uint8
```

Commonly used for binary data.

```go
var b byte = 255
```

---

# Floating Point Numbers

```go
float32
float64
```

Example:

```go
pi := 3.14159
```

Go infers:

```go
float64
```

---

```go
var f float32 = 3.14
```

---

# Complex Numbers

Built-in support.

```go
complex64
complex128
```

Example:

```go
c := complex(3, 4)

fmt.Println(c)
```

Output:

```text
(3+4i)
```

Access parts:

```go
real(c)
imag(c)
```

---

# Boolean

```go
var isAdmin bool = true
```

Possible values:

```go
true
false
```

Example:

```go
loggedIn := true

if loggedIn {
    fmt.Println("Welcome")
}
```

---

# Runes

A rune represents a Unicode code point.

Alias:

```go
type rune = int32
```

Example:

```go
r := 'A'
```

```go
fmt.Printf("%T\n", r)
```

Output:

```text
int32
```

Unicode example:

```go
r := '你'
```

---

Iterating a string:

```go
for _, r := range "Hello"
{
    fmt.Printf("%c\n", r)
}
```

Each value is a rune.

---

# Strings

Go strings are immutable.

```go
name := "Go"
```

Cannot do:

```go
name[0] = 'P'
```

Compile error.

---

# Raw String Literals

Backticks:

```go
text := `Hello
World
Go`
```

Output:

```text
Hello
World
Go
```

No escape sequences are processed.

```go
path := `C:\Users\Arno`
```

Exactly as written.

---

# Interpreted String Literals

Double quotes:

```go
text := "Hello\nWorld"
```

Output:

```text
Hello
World
```

Escape sequences work:

```go
\n
\t
\"
\\
```

Example:

```go
fmt.Println("Go\tLanguage")
```

---

# Type Conversion

Go does not perform implicit numeric conversions.

Invalid:

```go
var x int = 10
var y float64 = x
```

Compile error.

---

Explicit conversion:

```go
var x int = 10

var y float64 = float64(x)
```

---

Example:

```go
a := 10
b := 3

fmt.Println(float64(a) / float64(b))
```

Output:

```text
3.3333333333333335
```

Without conversion:

```go
fmt.Println(a / b)
```

Output:

```text
3
```

Integer division truncates.

---

# String Conversion

Number → String

```go
import "strconv"

s := strconv.Itoa(42)
```

String → Number

```go
n, err := strconv.Atoi("42")
```

---

# 3. Commands & Docs

---

## Create a Module

```bash
go mod init myapp
```

Creates:

```text
go.mod
```

---

## Run Code

```bash
go run main.go
```

Or:

```bash
go run .
```

Run the current module.

---

## Build

```bash
go build
```

Produces executable.

Build specific package:

```bash
go build ./...
```

---

## Format Code

```bash
go fmt
```

Format entire project:

```bash
go fmt ./...
```

This is the standard formatter used by virtually all Go developers.

---

## Vet Code

Static analysis:

```bash
go vet
```

Example issues:

* Wrong format strings
* Suspicious code
* Common mistakes

---

## Test

Run tests:

```bash
go test
```

All packages:

```bash
go test ./...
```

Verbose:

```bash
go test -v
```

---

## Benchmark

```bash
go test -bench=.
```

---

## List Packages

```bash
go list
```

All packages:

```bash
go list ./...
```

---

## Download Dependencies

```bash
go get github.com/gin-gonic/gin
```

---

## Clean Dependencies

```bash
go mod tidy
```

One of the most frequently used commands.

---

# Documentation Commands

## Package Documentation

```bash
go doc fmt
```

Shows documentation for the `fmt` package.

---

## Function Documentation

```bash
go doc fmt.Println
```

Output includes:

```go
func Println(a ...any) (n int, err error)
```

and its description.

---

## Local Documentation Server

Install:

```bash
go install golang.org/x/tools/cmd/godoc@latest
```

Run:

```bash
godoc -http=:6060
```

Open:

```text
http://localhost:6060
```

Browse documentation locally.

---