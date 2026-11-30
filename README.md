# chatapp
A real-time messaging application built with Go, WebSockets, React Native, and PostgreSQL. Exploring one-to-one chat, instant message delivery, authentication, message persistence, and connection management.


This project focuses on building a scalable real-time messaging system with instant communication between users, persistent message storage, and reliable connection management.

## 🚀 Tech Stack

### Backend
- Go (Golang)
- WebSockets
- REST APIs
- PostgreSQL
- JWT Authentication

### Frontend
- React Native
- TypeScript
- WebSocket Client
- REST API Integration

### Database
- PostgreSQL

## ✨ Features

- [ ] User registration and login
- [ ] JWT-based authentication
- [ ] One-to-one real-time messaging
- [ ] WebSocket connection management
- [ ] Instant message delivery
- [ ] Message persistence in PostgreSQL
- [ ] Chat history retrieval
- [ ] Online and offline user status
- [ ] Automatic WebSocket reconnection
- [ ] Message delivery acknowledgements
- [ ] Typing indicators
- [ ] Read receipts
- [ ] Push notifications

## 🏗️ Project Architecture

```text
                 React Native App
                        |
                REST API / WebSocket
                        |
                  Go Backend
                        |
              WebSocket Connection
                        |
                Message Handler
                        |
                  PostgreSQL
                        |
                 Message Storage
```

## 📁 Project Structure

```text
chatapp/
│
├── backend/
│   ├── cmd/
│   ├── internal/
│   │   ├── auth/
│   │   ├── chat/
│   │   ├── websocket/
│   │   └── database/
│   ├── migrations/
│   └── go.mod
│
├── mobile/
│   ├── src/
│   │   ├── components/
│   │   ├── screens/
│   │   ├── services/
│   │   └── navigation/
│   └── package.json
│
├── docs/
│   └── architecture.md
│
├── .gitignore
└── README.md
```

## ⚙️ Getting Started

### Prerequisites

- Go
- Node.js and npm
- React Native development environment
- PostgreSQL
- Android Studio or an Android device

### Backend Setup

```bash
cd backend

go mod tidy

go run ./cmd/server
```

### Mobile App Setup

```bash
cd mobile

npm install

npm start
```

Follow the React Native setup instructions for running the application on Android or iOS.

## 🔄 Messaging Workflow

1. User logs into the application.
2. Client establishes an authenticated WebSocket connection.
3. User sends a message to another user.
4. Go backend processes the incoming message.
5. Message is stored in PostgreSQL.
6. Backend delivers the message to the recipient through WebSocket.
7. Recipient receives the message in real time.
8. Offline recipients can retrieve persisted messages after reconnecting.

## 🎯 Project Goals

- Understand WebSocket communication using Go.
- Implement real-time messaging architecture.
- Explore concurrent connection handling using goroutines and channels.
- Integrate React Native with a Go backend.
- Implement reliable message persistence using PostgreSQL.
- Explore scalable messaging architecture and best practices.

## 🛣️ Future Enhancements

- Group messaging
- Image and file sharing
- Voice and video calling integration
- Push notifications
- End-to-end encryption
- Message editing and deletion
- Message search
- Multi-device synchronization

## 📌 Project Status

**Status:** Proof of Concept (POC) – In Development

Features will be implemented incrementally as part of the learning and development process.

## 👩‍💻 Author

Personal development project focused on exploring real-time communication, backend engineering, mobile development, and modern application architecture.

---

**Learn. Build. Connect. 🚀**
