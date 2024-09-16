# TCPChat
TCPChat is a Go-based implementation of a simple chat system using a Server-Client architecture, inspired by the NetCat utility. This project creates a group chat where multiple clients can connect to a server, send messages, and receive updates in real-time.

## Objectives
The goal of this project is to recreate the functionalities of NetCat in a chat application that supports the following features:

TCP Connection: Establish a TCP connection between a server and multiple clients (one-to-many relationship).
Client Naming: Each client must provide a unique name upon connection.
Connection Control: The server should manage a maximum of 10 concurrent connections.
Message Handling: Clients can send messages that are timestamped and prefixed with the sender's name.
Message Synchronization: New clients joining the chat should receive all previous messages.
Join/Leave Notifications: The server should notify all clients when a new client joins or when a client leaves.
Non-Empty Messages: Empty messages should not be broadcasted to other clients.
Default Port: If no port is specified, the application defaults to port 8989.
Requirements
Language: Go
Concurrency: Utilize Go-routines for handling concurrent connections.
Synchronization: Use channels or mutexes to manage concurrent access and communication.
Error Handling: Properly handle errors on both server and client sides.
Testing: Implement unit tests for both server and client functionalities.
Good Practices: Follow Go best practices for clean and maintainable code.
### Installation
#### Clone the Repository:

```bash
git clone https://github.com/yourusername/TCPChat.git
cd TCPChat
```
Build the Project:

```bash
go build
```
Usage
Start the Server:

```bash
go run . [port]
```
If no port is specified, the server will listen on port 8989.
Connect Clients:
```bash
nc [server_ip] [port]
```
Upon connection, the client will be greeted with a Linux logo and prompted to enter their name.
Client Interaction:

Clients can send messages, and they will be displayed to all connected clients in the format:
```less
[YYYY-MM-DD HH:MM:SS][client.name]:[client.message]
```
Messages are timestamped and include the sender’s name.
Join/Leave Notifications:

When a client joins or leaves, the server will notify all other connected clients.
##### Example
Server:

```bash
$ go run . 2525
Listening on the port :2525
```
Client 1 (Yenlik):
```bash
$ nc localhost 2525
Welcome to TCP-Chat!
         _nnnn_
        dGGGGMMb
       @p~qp~~qMb
       M|@||@) M|
       @,----.JM|
      JS^\__/  qKL
     dZP        qKRb
    dZP          qKKb
   fZP            SMMb
   HZM            MMMM
   FqM            MMMM
 __| ".        |\dS"qML
 |    `.       | `' \Zq
_)      \.___.,|     .'
\____   )MMMMMP|   .'
     `-'       `--'
[ENTER YOUR NAME]: Yenlik
[2020-01-20 16:03:43][Yenlik]:hello
[2020-01-20 16:03:46][Yenlik]:How are you?
```
Client 2 (Lee):


```bash
$ nc localhost 2525
Welcome to TCP-Chat!
         _nnnn_
        dGGGGMMb
       @p~qp~~qMb
       M|@||@) M|
       @,----.JM|
      JS^\__/  qKL
     dZP        qKRb
    dZP          qKKb
   fZP            SMMb
   HZM            MMMM
   FqM            MMMM
 __| ".        |\dS"qML
 |    `.       | `' \Zq
_)      \.___.,|     .'
\____   )MMMMMP|   .'
     `-'       `--'
[ENTER YOUR NAME]: Lee
```
Messages exchanged:
```less
[2020-01-20 16:03:43][Yenlik]:hello
[2020-01-20 16:03:46][Yenlik]:How are you?
[2020-01-20 16:04:15][Lee]:Hi everyone!
[2020-01-20 16:04:32][Lee]:How are you?
```
Allowed Packages
io
log
os
fmt
net
sync
time
bufio
errors
strings
reflect
Contributing
Contributions are welcome! Please submit a pull request or open an issue if you encounter any problems or have suggestions for improvements.

###### License
This project is licensed under the MIT License - see the LICENSE file for details.

#### Acknowledgements
Inspired by NetCat and its functionalities.
Special thanks to the Go community for their support and libraries.