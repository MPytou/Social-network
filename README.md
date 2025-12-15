# Projet_ASA

Overview
- Frontend: `frontend-ProjetASA` (Angular 19, standalone components).
- Backend (Go): `backend-ProjetASA-Go` (Gin + SQLite, simple REST API under `/posts`).

## Quick start (development)

1) Start the Go backend
	 - Open a terminal and run:
		 `cd backend-ProjetASA-Go; go run main.go`
	 - Server listens on `http://localhost:8080` and exposes endpoints:
		 - `http://localhost:8080/posts' -> Posts
		 - 'http://localhost:8080/auth/users' -> Comptes
	 - The server uses a local SQLite file `data.db` in the `backend-ProjetASA-Go` folder.

2) Start the Angular frontend
	 - Open another terminal and run:
		 `cd frontend-ProjetASA; npm install; npm start`
	 - App will be served at `http://localhost:4200` by the Angular dev server.








