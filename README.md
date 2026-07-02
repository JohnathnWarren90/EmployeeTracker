# EmployeeTracker

A command-line employee management tool built with Go.

EmployeeTracker is a backend-focused CLI application designed to manage employee data using a clean separation between commands, services, storage, and models.

The project currently uses JSON file storage and includes CRUD operations, employee assignments, and automated testing.

## Features

- Create employees
- View employees
- Update employee information
- Delete employees
- Assign employee roles
- Assign employee shifts
- Persistent JSON storage
- Input validation helpers
- Automated tests

## Project Structure

EmployeeTracker
│
├── cmd
│ └── command.go
│
├── models
│ └── usermodel.go
│
├── service
│ └── user_service.go
│
├── storage
│ └── json.go
│
├── utils
│ └── helpers.go
│
├── main.go
└── go.mod

## Architecture

The project follows a layered structure:

Command Layer (cmd)

Handles:

- CLI arguments
- User input
- Displaying output

The command layer does not contain business logic.

Service Layer (service)

Handles:

- Creating users
- Updating users
- Deleting users
- Assigning roles
- Assigning shifts

This is where the application logic lives.

Storage Layer (storage)

Handles:

- Reading JSON data
- Writing JSON data
- Creating storage folders/files

The storage layer manages persistence.

Models Layer (models)

Contains application data structures.

Example:

```go
type User struct {
ID        int
FirstName string
LastName  string
Role      string
Shift     []Shift
}
```

Utils Layer (utils)

Contains reusable helper functions:

- User input handling
- String conversion
- ID generation

⸻

## Usage

Build the application:

```bash
go build
```

Run commands:

Create Employee

```bash
EmployeeTracker create new
```

Example:

```text
First Name: John
Last Name: Smith
User Was Created!
```

View Employees

```bash
EmployeeTracker view
```

Example:

```text
ID: 1
Name: John Smith
Role: Manager
Shift: 1st Shift
```

Assign Shift

```bash
EmployeeTracker assign shift
```

Assign Role

```bash
EmployeeTracker assign role
```

Update Employee

```bash
EmployeeTracker update
```

Delete Employee

```bash
EmployeeTracker del
```

⸻

## Storage

Employee data is currently stored using JSON.

Example:

```text
UserCreation/
└── users.json
```

The application loads existing users, modifies data, and saves updates back to the JSON file.

⸻

## Testing

Tests are written using Go’s built-in testing package.

Run all tests:

```bash
go test ./...
```

Current tests cover:

- User creation
- User updates
- User deletion
- User loading/saving
- Shift assignment
- Input handling
- ID generation
- Utility functions

⸻

## Future Improvements

Planned improvements:

- REST API using Go net/http
- HTTP handlers
- Database support (SQLite/PostgreSQL)
- Authentication
- Docker support
- Web interface
- Improved CLI parsing

⸻

## Technologies

- Go
- JSON Storage
- Go Testing Package
- Standard Library

⸻

## Goal

EmployeeTracker is being developed as a learning project focused on backend development concepts:

- Application architecture
- Data persistence
- CRUD systems
- Testing
- Future API development
