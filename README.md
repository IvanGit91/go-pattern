# Go Design Patterns

A comprehensive collection of design patterns implemented in Go, demonstrating classic software design patterns with practical, runnable examples. This repository serves as a learning resource and reference guide for developers looking to understand and implement design patterns in Go.

## Table of Contents

- [Overview](#overview)
- [Getting Started](#getting-started)
- [Design Patterns](#design-patterns)
  - [Creational Patterns](#creational-patterns)
  - [Structural Patterns](#structural-patterns)
- [Pattern Structure](#pattern-structure)
- [Running the Examples](#running-the-examples)
- [Pattern Details](#pattern-details)
- [Best Practices](#best-practices)
- [Contributing](#contributing)
- [Resources](#resources)
- [License](#license)

## Overview

This repository contains implementations of the most commonly used design patterns in software engineering. Each pattern is implemented with:

- **Clear, idiomatic Go code**
- **Practical examples and use cases**
- **Comprehensive documentation**
- **Runnable main functions for testing**

Design patterns are reusable solutions to commonly occurring problems in software design. They represent best practices and provide a common vocabulary for developers to communicate complex design concepts.

## Getting Started

### Prerequisites

- Go 1.21 or higher
- Basic understanding of Go programming
- Familiarity with object-oriented programming concepts

### Installation

```bash
# Clone the repository
git clone <repository-url>
cd go-pattern

# Initialize Go module (if needed)
go mod tidy

# Test installation by running an example
go run singleton/main.go
```

### Quick Start

```bash
# Run individual pattern examples
go run factory/mainFactory1.go
go run singleton/main.go
go run decorator/main.go

# Build all examples
go build ./...
```

## Design Patterns

### Creational Patterns

Creational patterns deal with object creation mechanisms, providing flexibility in what gets created, who creates it, how it gets created, and when.

| Pattern | Description | Use Case | Status |
|---------|-------------|----------|--------|
| **[Factory Method](#factory-method)** | Creates objects without specifying exact classes | When you need to create objects but want to defer the decision of which class to instantiate | ✅ Implemented |
| **[Abstract Factory](#abstract-factory)** | Creates families of related objects | When you need to create multiple related products | ✅ Implemented |
| **[Builder](#builder)** | Constructs complex objects step by step | When creating objects with many optional parameters | ✅ Implemented |
| **[Singleton](#singleton)** | Ensures only one instance of a class exists | When you need exactly one instance (database connections, logging) | ✅ Implemented |

### Structural Patterns

Structural patterns deal with object composition and typically identify simple ways to realize relationships between different objects.

| Pattern | Description | Use Case | Status |
|---------|-------------|----------|--------|
| **[Adapter](#adapter)** | Allows incompatible interfaces to work together | When you need to use an existing class with an incompatible interface | ✅ Implemented |
| **[Decorator](#decorator)** | Adds behavior to objects dynamically | When you want to add responsibilities to objects without subclassing | ✅ Implemented |
| **[Facade](#facade)** | Provides a simplified interface to a complex subsystem | When you want to hide the complexity of a system | ✅ Implemented |
| **[Proxy](#proxy)** | Provides a placeholder or surrogate for another object | When you need to control access to an object | ✅ Implemented |

## Pattern Structure

Each pattern follows a consistent directory structure:

```
pattern-name/
├── main.go                    # Main executable demonstrating the pattern
├── pattern-name1/            # Implementation package
│   ├── interface.go          # Interface definitions
│   ├── concrete_impl.go      # Concrete implementations
│   └── factory.go            # Factory or creator classes (if applicable)
└── README.md                 # Pattern-specific documentation (optional)
```

## Running the Examples

### Individual Patterns

```bash
# Factory Method Pattern
go run factory/mainFactory1.go
go run factory/mainFactory2.go

# Abstract Factory Pattern
go run abstractfactory/mainAbstractFactory1.go

# Builder Pattern
go run builder/main.go

# Singleton Pattern
go run singleton/main.go

# Adapter Pattern
go run adapter/main.go

# Decorator Pattern
go run decorator/main.go

# Facade Pattern
go run facade/main.go

# Proxy Pattern
go run proxy/main.go
```

### Testing All Patterns

```bash
# Run all main files to verify functionality
find . -name "main*.go" -exec go run {} \;

# Build all packages to check for compilation errors
go build ./...
```

## Pattern Details

### Creational Patterns

#### Factory Method
**Intent:** Create objects without specifying the exact class to create.

**Implementation:**
- [`factory/mainFactory1.go`](factory/mainFactory1.go) - File storage factory
- [`factory/mainFactory2.go`](factory/mainFactory2.go) - Gun factory example

```bash
go run factory/mainFactory1.go
go run factory/mainFactory2.go
```

**Key Components:**
- **Product Interface**: Common interface for created objects
- **Concrete Products**: Specific implementations
- **Factory**: Creates products based on input parameters

#### Abstract Factory
**Intent:** Create families of related objects without specifying their concrete classes.

**Implementation:**
- [`abstractfactory/mainAbstractFactory1.go`](abstractfactory/mainAbstractFactory1.go) - Sports brand factory

```bash
go run abstractfactory/mainAbstractFactory1.go
```

**Key Components:**
- **Abstract Factory Interface**: Declares methods for creating product families
- **Concrete Factories**: Implement creation methods for specific product families
- **Product Families**: Related products (e.g., Nike shoes & shirts, Adidas shoes & shirts)

#### Builder
**Intent:** Construct complex objects step by step.

**Implementation:**
- [`builder/main.go`](builder/main.go) - Object construction with multiple parameters

```bash
go run builder/main.go
```

**Key Components:**
- **Builder Interface**: Declares construction steps
- **Concrete Builder**: Implements construction steps
- **Director**: Orchestrates the building process

#### Singleton
**Intent:** Ensure a class has only one instance and provide global access to it.

**Implementation:**
- [`singleton/main.go`](singleton/main.go) - Thread-safe singleton with double-checked locking

```bash
go run singleton/main.go
```

**Key Components:**
- **Thread Safety**: Uses mutex for concurrent access
- **Lazy Initialization**: Creates instance only when needed
- **Double-Checked Locking**: Optimizes performance

### Structural Patterns

#### Adapter
**Intent:** Allow incompatible interfaces to work together.

**Implementation:**
- [`adapter/main.go`](adapter/main.go) - Interface adaptation example

```bash
go run adapter/main.go
```

**Key Components:**
- **Target Interface**: The interface that clients expect
- **Adaptee**: Existing class with incompatible interface
- **Adapter**: Makes adaptee compatible with target interface

#### Decorator
**Intent:** Attach additional responsibilities to objects dynamically.

**Implementation:**
- [`decorator/main.go`](decorator/main.go) - Pizza topping decorator

```bash
go run decorator/main.go
```

**Key Components:**
- **Component Interface**: Common interface for decorators and concrete objects
- **Concrete Component**: Basic implementation
- **Decorators**: Add additional behavior

#### Facade
**Intent:** Provide a unified interface to a set of interfaces in a subsystem.

**Implementation:**
- [`facade/main.go`](facade/main.go) - Simplified interface to complex subsystem

```bash
go run facade/main.go
```

**Key Components:**
- **Facade**: Simplified interface to complex subsystem
- **Subsystem Classes**: Complex components hidden behind facade

#### Proxy
**Intent:** Provide a surrogate or placeholder for another object to control access to it.

**Implementation:**
- [`proxy/main.go`](proxy/main.go) - Access control proxy

```bash
go run proxy/main.go
```

**Key Components:**
- **Subject Interface**: Common interface for proxy and real subject
- **Real Subject**: The actual object being proxied
- **Proxy**: Controls access to the real subject

## Best Practices

### Go-Specific Considerations

1. **Interface Design**
   - Keep interfaces small and focused
   - Define interfaces at the point of use
   - Use composition over inheritance

2. **Error Handling**
   - Return errors explicitly
   - Handle errors at appropriate levels
   - Use meaningful error messages

3. **Concurrency**
   - Use channels for communication
   - Protect shared state with mutexes
   - Prefer goroutines over threads

4. **Memory Management**
   - Avoid memory leaks with proper resource cleanup
   - Use `defer` for cleanup operations
   - Be mindful of goroutine lifecycles

### Design Pattern Guidelines

1. **Don't Overuse Patterns**
   - Use patterns when they solve actual problems
   - Avoid premature abstraction
   - Keep solutions simple

2. **Understand the Context**
   - Know when to apply each pattern
   - Consider alternatives
   - Think about future maintenance

3. **Go Idioms**
   - Embrace Go's simplicity
   - Use interfaces effectively
   - Follow Go naming conventions

## Project Structure

```
go-pattern/
├── abstractfactory/           # Abstract Factory pattern implementations
│   ├── abstractfactory1/     # Sports brand factory example
│   └── mainAbstractFactory1.go
├── adapter/                  # Adapter pattern implementations
│   ├── adapter1/            # Interface adaptation
│   └── main.go
├── builder/                 # Builder pattern implementations
│   ├── builder1/            # Object construction
│   └── main.go
├── decorator/               # Decorator pattern implementations
│   ├── decorator1/          # Pizza topping example
│   └── main.go
├── facade/                  # Facade pattern implementations
│   ├── facade1/             # Subsystem simplification
│   └── main.go
├── factory/                 # Factory Method pattern implementations
│   ├── factory1/            # File storage factory
│   ├── factory2/            # Gun factory
│   ├── mainFactory1.go
│   └── mainFactory2.go
├── proxy/                   # Proxy pattern implementations
│   ├── proxy1/              # Access control proxy
│   └── main.go
├── singleton/               # Singleton pattern implementations
│   ├── singleton1/          # Thread-safe singleton
│   └── main.go
├── go.mod                   # Go module definition
├── LICENSE                  # MIT License
└── README.md               # This documentation
```

## Contributing

Contributions are welcome! Here's how you can help:

### Adding New Patterns

1. **Fork the repository**
2. **Create a new pattern directory**: `mkdir new-pattern`
3. **Implement the pattern** with the standard structure:
   ```
   new-pattern/
   ├── main.go
   ├── new-pattern1/
   │   ├── interface.go
   │   └── implementation.go
   ```
4. **Add comprehensive examples and documentation**
5. **Update this README** with pattern details
6. **Submit a pull request**

### Pattern Implementation Guidelines

- **Follow Go conventions** and idioms
- **Include comprehensive comments** explaining the pattern
- **Provide practical examples** that demonstrate real-world usage
- **Add error handling** where appropriate
- **Include tests** when beneficial
- **Document the problem** the pattern solves

### Documentation Standards

- Update the pattern table in this README
- Include usage examples and code snippets
- Explain when and why to use the pattern
- Provide references to additional resources

## Resources

### Design Patterns Books
- **"Design Patterns: Elements of Reusable Object-Oriented Software"** by Gang of Four
- **"Head First Design Patterns"** by Freeman & Freeman
- **"Effective Go"** - Official Go documentation

### Online Resources
- [Go Design Patterns](https://github.com/tmrts/go-patterns)
- [Refactoring Guru - Design Patterns](https://refactoring.guru/design-patterns)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://golang.org/doc/effective_go.html)

### Go-Specific Resources
- [Go Blog](https://blog.golang.org/)
- [Go Documentation](https://golang.org/doc/)
- [Go Style Guide](https://github.com/golang/go/wiki/CodeReviewComments)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

### MIT License Summary

The MIT License is a permissive free software license that allows you to:

- ✅ **Use** - Use the code for any purpose
- ✅ **Modify** - Make changes to the code
- ✅ **Distribute** - Share the original or modified code
- ✅ **Sublicense** - Include in proprietary software
- ✅ **Sell** - Use in commercial projects

**Requirements:**
- Include the original copyright notice and license text

**Limitations:**
- No warranty or liability protection for the authors

---

## Support

If you find this project helpful, please consider:

- ⭐ **Starring the repository**
- 🐛 **Reporting issues or bugs**
- 💡 **Suggesting new patterns or improvements**
- 🤝 **Contributing code or documentation**
- 📢 **Sharing with other developers**

For questions, suggestions, or discussions about design patterns in Go, please open an issue on the project repository.

## Acknowledgments

This project is inspired by:
- The original Gang of Four design patterns
- The Go community's emphasis on simplicity and readability
- Various open-source Go pattern implementations

**Happy coding!** 🚀
