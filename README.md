# Data Storage User Service

## Installation

1. Clone the repository:
```
git clone https://gitlab.com/XasterismX/data-storage-user-service.git
```

2. Install the required dependencies:
```
go mod download
```

3. Set up the environment variables:
    - Create a `.env` file in the root directory of the project.
    - Add the following variables to the `.env` file:
      ```
      POSTGRES_USER=your_postgres_username
      POSTGRES_PASSWORD=your_postgres_password
      POSTGRES_DB=your_postgres_database
      SALT=10
      ```

4. Start the PostgreSQL database using the provided `docker-compose.yml` file:
```
docker-compose up -d
```

5. Build and run the application:
```
go build -o main .
./main
```

## Usage

The application provides a gRPC API for managing user data. The following operations are available:

- `GetUser`: Retrieves a user by their ID.
- `GetAllUsers`: Retrieves all users.
- `CreateUser`: Creates a new user.

You can use a gRPC client to interact with the API.

## API

The application exposes the following gRPC API:

```protobuf
service UserService {
  rpc GetUser(UserRequest) returns (UserResponse) {}
  rpc GetAllUsers(Empty) returns (GetAllUsersResponse) {}
  rpc CreateUser(CreateUserRequest) returns (CreateUserResponse) {}
}

message UserRequest {
  string id = 1;
}

message UserResponse {
  string id = 1;
  string username = 2;
  string password = 3;
}

message GetAllUsersResponse {
  repeated UserResponse users = 1;
}

message CreateUserRequest {
  string username = 1;
  string password = 2;
}

message CreateUserResponse {
  string data = 1;
}

message Empty {}
```

## Contributing

1. Fork the repository.
2. Create a new branch for your feature or bug fix.
3. Implement your changes.
4. Test your changes.
5. Submit a pull request.

## License

This project is licensed under the [MIT License](LICENSE).
