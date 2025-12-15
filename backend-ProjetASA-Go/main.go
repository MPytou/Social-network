package main

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

// Post représente une publication sur le réseau social
// Chaque post peut être public (isPrivate=false) ou privé (isPrivate=true, visible uniquement par les amis)
type Post struct {
	ID        int    `json:"id"`        // Identifiant unique du post
	Author    string `json:"author"`    // Nom d'utilisateur de l'auteur
	Content   string `json:"content"`   // Contenu textuel du post
	IsPrivate bool   `json:"isPrivate"` // true = visible uniquement par les amis, false = visible par tous
}

// User représente un utilisateur du système
type User struct {
	ID             int    `json:"id"`             // Identifiant unique de l'utilisateur
	Username       string `json:"username"`       // Nom d'utilisateur (unique)
	Email          string `json:"email"`          // Adresse email (unique)
	Role           string `json:"role"`           // Rôle de l'utilisateur ("user" ou "admin")
	DefaultPrivacy bool   `json:"defaultPrivacy"` // Paramètre par défaut pour les nouveaux posts (true = privé, false = public)
}

// UserDebug est utilisé pour afficher les utilisateurs avec leurs mots de passe (pour debug/tests uniquement)
type UserDebug struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Password string `json:"password"` // ⚠️ À ne pas utiliser en production
}

// AuthRequest représente une requête d'authentification (login ou register)
type AuthRequest struct {
	Username string `json:"username"`        // Nom d'utilisateur
	Password string `json:"password"`        // Mot de passe (en texte clair pour simplifier)
	Email    string `json:"email,omitempty"` // Email (optionnel, généré automatiquement si absent)
}

// AuthResponse représente la réponse après une authentification réussie
type AuthResponse struct {
	User  User   `json:"user"`  // Informations de l'utilisateur connecté
	Token string `json:"token"` // Token d'authentification (simplifié pour le moment)
}

// Message représente un message privé entre deux utilisateurs
// Les messages ne peuvent être échangés qu'entre amis
type Message struct {
	ID        int    `json:"id"`        // Identifiant unique du message
	SenderID  int    `json:"sendID"`    // ID de l'expéditeur
	ReceiveID int    `json:"receiveID"` // ID du destinataire
	Content   string `json:"content"`   // Contenu du message
}

// ConversationSummary représente un résumé de conversation avec un ami
type ConversationSummary struct {
	PeerID   int    `json:"peerId"`   // ID de l'ami
	PeerName string `json:"peerName"` // Nom d'utilisateur de l'ami
	LastText string `json:"lastText"` // Dernier message échangé (ou vide s'il n'y en a pas)
}

// FriendRequest représente une demande d'ami
type FriendRequest struct {
	ID         int    `json:"id"`         // Identifiant unique de la demande
	FromUserId int    `json:"fromUserId"` // ID de l'utilisateur qui envoie la demande
	FromName   string `json:"fromName"`   // Nom de l'expéditeur
	ToUserId   int    `json:"toUserId"`   // ID de l'utilisateur qui reçoit la demande
	ToName     string `json:"toName"`     // Nom du destinataire
	Status     string `json:"status"`     // Statut: "pending" (en attente), "accepted" (acceptée), "rejected" (refusée)
}

// DB est la connexion globale à la base de données SQLite
// DB est la connexion globale à la base de données SQLite
var DB *sql.DB

// main est le point d'entrée de l'application
// Elle initialise la base de données, configure le serveur web et démarre l'écoute sur le port 8080
func main() {
	// Connexion à la base de données SQLite
	var err error
	DB, err = sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal("Erreur connexion SQLite :", err)
	}

	// Créer les tables et initialiser les données de test
	createTables()
	seedTestUsers()

	// Initialiser le routeur Gin
	r := gin.Default()

	log.Println("=== Démarrage du serveur Gin sur :8080 ===")

	// Middleware CORS pour permettre les requêtes cross-origin depuis le frontend Angular (localhost:4200)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, X-Username")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// ===== ROUTES D'AUTHENTIFICATION =====
	// Ces endpoints gèrent l'inscription, la connexion et la récupération des utilisateurs
	r.POST("/auth/register", handleRegister) // Créer un nouveau compte
	r.POST("/auth/login", handleLogin)       // Se connecter avec username/password
	r.GET("/auth/users", handleGetUsers)     // Récupérer la liste de tous les utilisateurs (debug)

	// ===== ROUTES DE GESTION DES UTILISATEURS =====

	// PUT /users/:userId/privacy - Mettre à jour les paramètres de confidentialité d'un utilisateur
	// Ce endpoint modifie le paramètre defaultPrivacy de l'utilisateur ET met à jour tous ses posts existants
	r.PUT("/users/:userId/privacy", func(c *gin.Context) {
		userIdStr := c.Param("userId")
		userId, err := strconv.Atoi(userIdStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "userId invalide"})
			return
		}

		var body struct {
			DefaultPrivacy bool `json:"defaultPrivacy"`
		}
		if err := c.BindJSON(&body); err != nil {
			log.Println("Erreur parse JSON:", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Requête invalide"})
			return
		}

		isPrivate := 0
		if body.DefaultPrivacy {
			isPrivate = 1
		}

		log.Printf("Mise à jour confidentialité userId=%d, defaultPrivacy=%v, isPrivate=%d", userId, body.DefaultPrivacy, isPrivate)

		// Mettre à jour le paramètre par défaut de l'utilisateur
		result, err := DB.Exec("UPDATE users SET defaultPrivacy = ? WHERE id = ?", isPrivate, userId)
		if err != nil {
			log.Println("Erreur UPDATE users:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur mise à jour confidentialité"})
			return
		}
		rowsAffected, _ := result.RowsAffected()
		log.Printf("Users UPDATE: %d lignes affectées", rowsAffected)

		// Mettre à jour TOUS les posts existants de cet utilisateur
		var username string
		err = DB.QueryRow("SELECT username FROM users WHERE id = ?", userId).Scan(&username)
		if err != nil {
			log.Println("Erreur récupération username:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur récupération username"})
			return
		}

		log.Printf("Username trouvé: %s, mise à jour de ses posts avec isPrivate=%d", username, isPrivate)

		result, err = DB.Exec("UPDATE posts SET isPrivate = ? WHERE author = ?", isPrivate, username)
		if err != nil {
			log.Println("Erreur UPDATE posts:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur mise à jour posts"})
			return
		}
		postsAffected, _ := result.RowsAffected()
		log.Printf("Posts UPDATE: %d posts affectés", postsAffected)

		c.JSON(http.StatusOK, gin.H{"message": "Confidentialité mise à jour", "defaultPrivacy": body.DefaultPrivacy, "postsUpdated": postsAffected})
	})

	// GET /users/:userId - Récupérer les informations d'un utilisateur spécifique
	// Retourne l'ID, username, email, role et defaultPrivacy de l'utilisateur
	r.GET("/users/:userId", func(c *gin.Context) {
		userIdStr := c.Param("userId")
		userId, err := strconv.Atoi(userIdStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "userId invalide"})
			return
		}

		var user User
		var defaultPrivacy int
		err = DB.QueryRow("SELECT id, username, email, role, defaultPrivacy FROM users WHERE id = ?", userId).Scan(
			&user.ID, &user.Username, &user.Email, &user.Role, &defaultPrivacy)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Utilisateur introuvable"})
			return
		}
		user.DefaultPrivacy = defaultPrivacy == 1

		c.JSON(http.StatusOK, user)
	})

	// DELETE /users/:userId - Supprimer un compte utilisateur et toutes ses données associées
	// Cette opération est irréversible et supprime : posts, messages, relations d'amitié, demandes d'ami
	r.DELETE("/users/:userId", func(c *gin.Context) {
		userIdStr := c.Param("userId")
		userId, err := strconv.Atoi(userIdStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "userId invalide"})
			return
		}

		log.Printf("Suppression du compte utilisateur ID: %d", userId)

		// Supprimer les posts de l'utilisateur
		_, err = DB.Exec("DELETE FROM posts WHERE author = (SELECT username FROM users WHERE id = ?)", userId)
		if err != nil {
			log.Println("Erreur suppression posts:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur suppression posts"})
			return
		}

		// Supprimer les messages de l'utilisateur
		_, err = DB.Exec("DELETE FROM messages WHERE sendID = ? OR receiveID = ?", userId, userId)
		if err != nil {
			log.Println("Erreur suppression messages:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur suppression messages"})
			return
		}

		// Supprimer les relations d'amitié
		_, err = DB.Exec("DELETE FROM friends WHERE userId = ? OR friendId = ?", userId, userId)
		if err != nil {
			log.Println("Erreur suppression friends:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur suppression friends"})
			return
		}

		// Supprimer les demandes d'amitié
		_, err = DB.Exec("DELETE FROM friend_requests WHERE fromUserId = ? OR toUserId = ?", userId, userId)
		if err != nil {
			log.Println("Erreur suppression friend_requests:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur suppression friend_requests"})
			return
		}

		// Supprimer l'utilisateur
		result, err := DB.Exec("DELETE FROM users WHERE id = ?", userId)
		if err != nil {
			log.Println("Erreur suppression user:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur suppression utilisateur"})
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Utilisateur introuvable"})
			return
		}

		log.Printf("✓ Compte utilisateur ID %d supprimé avec succès", userId)
		c.JSON(http.StatusOK, gin.H{"message": "Compte supprimé avec succès"})
	})

	// ===== ROUTES DE GESTION DES POSTS =====

	// GET /posts?userId=X - Récupérer les posts avec filtrage par confidentialité
	// Règles de visibilité:
	//   - Tous les posts publics (isPrivate=0) sont visibles par tout le monde
	//   - Les posts privés (isPrivate=1) sont visibles uniquement par l'auteur et ses amis
	//   - Sans userId, seuls les posts publics sont retournés
	r.GET("/posts", func(c *gin.Context) {
		userIdStr := c.Query("userId")
		var rows *sql.Rows
		var err error
		if userIdStr != "" {
			userId, convErr := strconv.Atoi(userIdStr)
			if convErr != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "userId invalide"})
				return
			}
			// Afficher: posts publics de tout le monde + posts privés des amis uniquement
			rows, err = DB.Query(`
				SELECT id, author, content, isPrivate FROM posts
				WHERE isPrivate = 0
					OR (isPrivate = 1 AND author IN (
						SELECT username FROM users WHERE id = ?
						UNION
						SELECT u.username FROM users u
						WHERE u.id IN (SELECT friendId FROM friends WHERE userId = ?)
					))
				ORDER BY id DESC`, userId, userId)
		} else {
			// Sans userId, afficher uniquement les posts publics
			rows, err = DB.Query("SELECT id, author, content, isPrivate FROM posts WHERE isPrivate = 0 ORDER BY id DESC")
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture posts"})
			return
		}
		defer rows.Close()

		var posts []Post
		for rows.Next() {
			var p Post
			var isPrivate int
			err := rows.Scan(&p.ID, &p.Author, &p.Content, &isPrivate)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture post"})
				return
			}
			p.IsPrivate = isPrivate == 1
			posts = append(posts, p)
		}

		c.JSON(http.StatusOK, posts)
	})

	// POST /posts - Créer un nouveau post
	// Si isPrivate n'est pas spécifié, utilise le paramètre defaultPrivacy de l'utilisateur
	r.POST("/posts", func(c *gin.Context) {
		var newPost Post
		if err := c.BindJSON(&newPost); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Requête invalide"})
			return
		}

		// Si isPrivate n'est pas explicitement défini, utiliser defaultPrivacy de l'utilisateur
		if !newPost.IsPrivate {
			var defaultPrivacy int
			err := DB.QueryRow("SELECT defaultPrivacy FROM users WHERE username = ?", newPost.Author).Scan(&defaultPrivacy)
			if err == nil {
				newPost.IsPrivate = defaultPrivacy == 1
			}
		}

		isPrivate := 0
		if newPost.IsPrivate {
			isPrivate = 1
		}

		result, err := DB.Exec("INSERT INTO posts (author, content, isPrivate) VALUES (?, ?, ?)", newPost.Author, newPost.Content, isPrivate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur insertion post"})
			return
		}

		id, _ := result.LastInsertId()
		newPost.ID = int(id)
		c.JSON(http.StatusCreated, newPost)
	})

	// DELETE /posts/:id - Supprimer un post
	// Autorisation: seul l'auteur du post ou un administrateur peut le supprimer
	// Utilise le header X-Username pour identifier le requester
	r.DELETE("/posts/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalide"})
			return
		}

		// Authorization: only author or admin can delete
		requester := c.GetHeader("X-Username")
		if requester == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Header X-Username requis"})
			return
		}

		var author string
		err = DB.QueryRow("SELECT author FROM posts WHERE id = ?", id).Scan(&author)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Post introuvable"})
			return
		}

		// check if requester is author
		if requester != author {
			// if not author, check if requester is admin
			var role string
			err = DB.QueryRow("SELECT role FROM users WHERE username = ?", requester).Scan(&role)
			if err != nil || role != "admin" {
				c.JSON(http.StatusForbidden, gin.H{"error": "Accès refusé"})
				return
			}
		}

		_, err = DB.Exec("DELETE FROM posts WHERE id = ?", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur suppression post"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Post supprimé"})
	})

	// PUT /posts/:id - Modifier un post existant
	// Autorisation: seul l'auteur du post ou un administrateur peut le modifier
	// Utilise le header X-Username pour identifier le requester
	r.PUT("/posts/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalide"})
			return
		}

		var updated Post
		if err := c.BindJSON(&updated); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Requête invalide"})
			return
		}

		// Authorization: only author or admin can update
		requester := c.GetHeader("X-Username")
		if requester == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Header X-Username requis"})
			return
		}

		var author string
		err = DB.QueryRow("SELECT author FROM posts WHERE id = ?", id).Scan(&author)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Post introuvable"})
			return
		}

		if requester != author {
			var role string
			err = DB.QueryRow("SELECT role FROM users WHERE username = ?", requester).Scan(&role)
			if err != nil || role != "admin" {
				c.JSON(http.StatusForbidden, gin.H{"error": "Accès refusé"})
				return
			}
		}

		_, err = DB.Exec("UPDATE posts SET author = ?, content = ? WHERE id = ?", updated.Author, updated.Content, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur mise à jour post"})
			return
		}

		updated.ID = id
		c.JSON(http.StatusOK, updated)
	})

	// ===== ROUTES DE GESTION DES MESSAGES =====
	// Les messages privés ne peuvent être échangés qu'entre utilisateurs qui sont amis

	// GET /messages?senderId=X&receiveId=Y - Récupérer tous les messages entre deux utilisateurs
	// Restrictions:
	//   - senderId et receiveId doivent être différents (pas de message à soi-même)
	//   - Les deux utilisateurs doivent être amis
	// Retourne les messages triés par ordre chronologique (id ASC)
	r.GET("/messages", func(c *gin.Context) {
		senderIdStr := c.Query("senderId")
		receiveIdStr := c.Query("receiveId")
		if senderIdStr == "" || receiveIdStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "senderId et receiveId requis"})
			return
		}
		senderId, err1 := strconv.Atoi(senderIdStr)
		receiveId, err2 := strconv.Atoi(receiveIdStr)
		if err1 != nil || err2 != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "IDs invalides"})
			return
		}

		// prevent messaging self
		if senderId == receiveId {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Impossible d'envoyer un message à soi-même"})
			return
		}

		// only if they are friends
		var cnt int
		if err := DB.QueryRow("SELECT COUNT(*) FROM friends WHERE userId = ? AND friendId = ?", senderId, receiveId).Scan(&cnt); err != nil || cnt == 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "Non amis"})
			return
		}

		rows, err := DB.Query(`SELECT id, sendID, receiveID, content FROM messages 
			WHERE (sendID = ? AND receiveID = ?) OR (sendID = ? AND receiveID = ?)
			ORDER BY id ASC`, senderId, receiveId, receiveId, senderId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture messages"})
			return
		}
		defer rows.Close()

		var messages []Message
		for rows.Next() {
			var m Message
			if err := rows.Scan(&m.ID, &m.SenderID, &m.ReceiveID, &m.Content); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture message"})
				return
			}
			messages = append(messages, m)
		}

		c.JSON(http.StatusOK, messages)
	})

	// POST /messages - Envoyer un nouveau message
	// Body: { senderId, receiveId, content }
	// Restrictions:
	//   - senderId et receiveId doivent être différents
	//   - Les deux utilisateurs doivent être amis
	r.POST("/messages", func(c *gin.Context) {
		var req Message
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Requête invalide"})
			return
		}
		if req.SenderID == 0 || req.ReceiveID == 0 || req.Content == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "senderId, receiveId et content requis"})
			return
		}

		// prevent messaging self
		if req.SenderID == req.ReceiveID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Impossible d'envoyer un message à soi-même"})
			return
		}

		var cnt int
		if err := DB.QueryRow("SELECT COUNT(*) FROM friends WHERE userId = ? AND friendId = ?", req.SenderID, req.ReceiveID).Scan(&cnt); err != nil || cnt == 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "Non amis"})
			return
		}

		result, err := DB.Exec("INSERT INTO messages (sendID, receiveID, content) VALUES (?, ?, ?)", req.SenderID, req.ReceiveID, req.Content)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur insertion message"})
			return
		}
		id, _ := result.LastInsertId()
		req.ID = int(id)
		c.JSON(http.StatusCreated, req)
	})

	// GET /conversations?userId=X - Récupérer la liste des conversations avec tous les amis
	// Retourne pour chaque ami:
	//   - peerId: ID de l'ami
	//   - peerName: nom d'utilisateur de l'ami
	//   - lastText: dernier message échangé (ou vide s'il n'y en a pas encore)
	// Les conversations sont triées par nom d'utilisateur de l'ami (ordre alphabétique)
	r.GET("/conversations", func(c *gin.Context) {
		userIdStr := c.Query("userId")
		if userIdStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "userId requis"})
			return
		}
		userId, err := strconv.Atoi(userIdStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "userId invalide"})
			return
		}

		// List all friends; include last message if it exists
		rows, err := DB.Query(`
			SELECT f.friendId AS peerId,
			       u.username AS peerName,
			       (
			         SELECT content FROM messages 
			         WHERE (sendID = ? AND receiveID = f.friendId) OR (sendID = f.friendId AND receiveID = ?) 
			         ORDER BY id DESC LIMIT 1
			       ) AS lastText
			FROM friends f
			JOIN users u ON u.id = f.friendId
			WHERE f.userId = ? AND f.friendId != ?
			GROUP BY f.friendId, u.username
			ORDER BY u.username ASC;
			`, userId, userId, userId, userId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture conversations"})
			return
		}
		defer rows.Close()

		var conversations []ConversationSummary
		for rows.Next() {
			var cs ConversationSummary
			if err := rows.Scan(&cs.PeerID, &cs.PeerName, &cs.LastText); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture conversation"})
				return
			}
			conversations = append(conversations, cs)
		}
		c.JSON(http.StatusOK, conversations)
	})

	// ===== ROUTES DE GESTION DES AMIS =====
	// Les relations d'amitié sont bidirectionnelles (A ami de B => B ami de A)

	// GET /friends?userId=X - Récupérer la liste des amis d'un utilisateur
	// Retourne un tableau vide si l'utilisateur n'a pas d'amis
	// Les amis sont triés par ordre alphabétique de username
	r.GET("/friends", func(c *gin.Context) {
		userIdStr := c.Query("userId")
		if userIdStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "userId requis"})
			return
		}
		userId, err := strconv.Atoi(userIdStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "userId invalide"})
			return
		}
		rows, err := DB.Query(`SELECT u.id, u.username, u.email, u.role FROM users u WHERE u.id IN (SELECT friendId FROM friends WHERE userId = ?) ORDER BY u.username`, userId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture amis"})
			return
		}
		defer rows.Close()
		var friends []User
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture ami"})
				return
			}
			friends = append(friends, u)
		}
		// Retourner un tableau vide si aucun ami au lieu de null
		if friends == nil {
			friends = []User{}
		}
		c.JSON(http.StatusOK, friends)
	})

	// POST /friends - Ajouter une relation d'amitié
	// Body: { userId, friendId }
	// Crée une relation bidirectionnelle (A et B deviennent amis)
	// Restrictions:
	//   - userId et friendId doivent être différents (pas de s'ajouter soi-même)
	r.POST("/friends", func(c *gin.Context) {
		var body struct {
			UserId   int `json:"userId"`
			FriendId int `json:"friendId"`
		}
		if err := c.BindJSON(&body); err != nil || body.UserId == 0 || body.FriendId == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "userId et friendId requis"})
			return
		}
		// prevent adding self as friend
		if body.UserId == body.FriendId {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Impossible de s'ajouter soi-même comme ami"})
			return
		}
		_, err1 := DB.Exec("INSERT OR IGNORE INTO friends (userId, friendId) VALUES (?, ?)", body.UserId, body.FriendId)
		_, err2 := DB.Exec("INSERT OR IGNORE INTO friends (userId, friendId) VALUES (?, ?)", body.FriendId, body.UserId)
		if err1 != nil || err2 != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur ajout ami"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "Ami ajouté"})
	})

	// DELETE /friends/:userId/:friendId - Supprimer une relation d'amitié
	// Supprime la relation bidirectionnelle (A et B ne sont plus amis)
	r.DELETE("/friends/:userId/:friendId", func(c *gin.Context) {
		userIdStr := c.Param("userId")
		friendIdStr := c.Param("friendId")
		userId, err1 := strconv.Atoi(userIdStr)
		friendId, err2 := strconv.Atoi(friendIdStr)
		if err1 != nil || err2 != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "IDs invalides"})
			return
		}
		_, err := DB.Exec("DELETE FROM friends WHERE (userId = ? AND friendId = ?) OR (userId = ? AND friendId = ?)", userId, friendId, friendId, userId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur suppression ami"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Ami supprimé"})
	})

	log.Println("Enregistrement des routes friend-requests...")

	// ===== ROUTES DE GESTION DES DEMANDES D'AMI =====
	// Système de demande d'ami avec statuts: pending, accepted, rejected

	// POST /friend-requests - Envoyer une demande d'ami
	// Body: { fromUserId, toUserId }
	// Comportements:
	//   - Crée une nouvelle demande si aucune n'existe
	//   - Réactive une demande rejetée (rejected -> pending)
	//   - Retourne une erreur si déjà amis ou si demande pending existe
	r.POST("/friend-requests", func(c *gin.Context) {
		var body struct {
			FromUserId int `json:"fromUserId"`
			ToUserId   int `json:"toUserId"`
		}
		if err := c.BindJSON(&body); err != nil || body.FromUserId == 0 || body.ToUserId == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "fromUserId et toUserId requis"})
			return
		}
		if body.FromUserId == body.ToUserId {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Impossible de s'envoyer une demande à soi-même"})
			return
		}

		// Vérifier si déjà amis
		var count int
		DB.QueryRow("SELECT COUNT(*) FROM friends WHERE userId = ? AND friendId = ?", body.FromUserId, body.ToUserId).Scan(&count)
		if count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Déjà amis"})
			return
		}

		// Vérifier s'il existe déjà une demande dans ce sens
		var existingStatus string
		err := DB.QueryRow("SELECT status FROM friend_requests WHERE fromUserId = ? AND toUserId = ?", body.FromUserId, body.ToUserId).Scan(&existingStatus)
		if err == nil {
			switch existingStatus {
			case "pending":
				c.JSON(http.StatusBadRequest, gin.H{"error": "Demande déjà envoyée"})
				return
			case "accepted":
				c.JSON(http.StatusBadRequest, gin.H{"error": "Déjà amis"})
				return
			case "rejected":
				_, updErr := DB.Exec("UPDATE friend_requests SET status = 'pending' WHERE fromUserId = ? AND toUserId = ?", body.FromUserId, body.ToUserId)
				if updErr != nil {
					log.Println("Erreur reactivation demande:", updErr)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur envoi demande"})
					return
				}
				c.JSON(http.StatusOK, gin.H{"message": "Demande renvoyée"})
				return
			}
		}

		// Si aucune demande existante (err == sql.ErrNoRows ou autre non fatale), on crée
		result, err := DB.Exec("INSERT INTO friend_requests (fromUserId, toUserId, status) VALUES (?, ?, 'pending')", body.FromUserId, body.ToUserId)
		if err != nil {
			log.Println("Erreur insertion friend_requests:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur envoi demande"})
			return
		}
		id, _ := result.LastInsertId()
		c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Demande d'ami envoyée"})
	})

	// GET /friend-requests - Récupérer les demandes d'ami
	// Deux modes selon les paramètres:
	//   - ?userId=X : demandes REÇUES par l'utilisateur X (statut pending uniquement)
	//   - ?fromUserId=Y : demandes ENVOYÉES par l'utilisateur Y (statut pending uniquement)
	// Les demandes sont triées par ID décroissant (les plus récentes en premier)
	r.GET("/friend-requests", func(c *gin.Context) {
		userIdStr := c.Query("userId")
		sentByStr := c.Query("fromUserId")

		if userIdStr == "" && sentByStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "userId ou fromUserId requis"})
			return
		}

		// Demandes reçues
		if userIdStr != "" {
			userId, err := strconv.Atoi(userIdStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "userId invalide"})
				return
			}

			rows, err := DB.Query(`
				SELECT fr.id, fr.fromUserId, u.username, fr.toUserId, fr.status
				FROM friend_requests fr
				JOIN users u ON fr.fromUserId = u.id
				WHERE fr.toUserId = ? AND fr.status = 'pending'
				ORDER BY fr.id DESC
			`, userId)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture demandes"})
				return
			}
			defer rows.Close()

			var requests []FriendRequest
			for rows.Next() {
				var req FriendRequest
				if err := rows.Scan(&req.ID, &req.FromUserId, &req.FromName, &req.ToUserId, &req.Status); err != nil {
					continue
				}
				requests = append(requests, req)
			}
			c.JSON(http.StatusOK, requests)
			return
		}

		// Demandes envoyées (pending) par fromUserId
		sentBy, err := strconv.Atoi(sentByStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "fromUserId invalide"})
			return
		}

		rows, err := DB.Query(`
			SELECT fr.id, fr.fromUserId, u.username, fr.toUserId, fr.status
			FROM friend_requests fr
			JOIN users u ON fr.toUserId = u.id
			WHERE fr.fromUserId = ? AND fr.status = 'pending'
			ORDER BY fr.id DESC
		`, sentBy)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture demandes envoyées"})
			return
		}
		defer rows.Close()

		var requests []FriendRequest
		for rows.Next() {
			var req FriendRequest
			var toName string
			if err := rows.Scan(&req.ID, &req.FromUserId, &toName, &req.ToUserId, &req.Status); err != nil {
				continue
			}
			req.ToName = toName
			requests = append(requests, req)
		}
		c.JSON(http.StatusOK, requests)
	})

	// PUT /friend-requests/:id/accept - Accepter une demande d'ami
	// Actions:
	//   1. Vérifie que la demande existe et est en statut "pending"
	//   2. Crée la relation d'amitié bidirectionnelle
	//   3. Met à jour le statut de la demande à "accepted"
	r.PUT("/friend-requests/:id/accept", func(c *gin.Context) {
		idStr := c.Param("id")
		requestId, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalide"})
			return
		}

		var req FriendRequest
		err = DB.QueryRow("SELECT id, fromUserId, toUserId, status FROM friend_requests WHERE id = ?", requestId).Scan(&req.ID, &req.FromUserId, &req.ToUserId, &req.Status)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Demande introuvable"})
			return
		}
		if req.Status != "pending" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Demande déjà traitée"})
			return
		}

		// Ajouter comme amis
		DB.Exec("INSERT OR IGNORE INTO friends (userId, friendId) VALUES (?, ?)", req.FromUserId, req.ToUserId)
		DB.Exec("INSERT OR IGNORE INTO friends (userId, friendId) VALUES (?, ?)", req.ToUserId, req.FromUserId)

		// Mettre à jour le statut
		DB.Exec("UPDATE friend_requests SET status = 'accepted' WHERE id = ?", requestId)

		c.JSON(http.StatusOK, gin.H{"message": "Demande acceptée"})
	})

	// PUT /friend-requests/:id/reject - Refuser une demande d'ami
	// Met à jour le statut de la demande de "pending" à "rejected"
	// Une demande rejetée peut être réactivée plus tard en envoyant une nouvelle demande
	r.PUT("/friend-requests/:id/reject", func(c *gin.Context) {
		idStr := c.Param("id")
		requestId, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalide"})
			return
		}

		result, err := DB.Exec("UPDATE friend_requests SET status = 'rejected' WHERE id = ? AND status = 'pending'", requestId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur rejet demande"})
			return
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Demande introuvable ou déjà traitée"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Demande refusée"})
	})

	// Démarrer le serveur HTTP sur le port 8080
	log.Println("=== Toutes les routes enregistrées, démarrage du serveur... ===")
	r.Run(":8080")
}

// ============================================================================
// FONCTIONS D'INITIALISATION DE LA BASE DE DONNÉES
// ============================================================================

// createTables crée toutes les tables nécessaires dans la base de données SQLite
// Les tables sont créées uniquement si elles n'existent pas déjà (CREATE TABLE IF NOT EXISTS)
// À la fin, des migrations sont appliquées pour ajouter des colonnes manquantes (ALTER TABLE)
func createTables() {
	// Table des utilisateurs
	// Stocke les informations de compte: email, password (texte clair), username, role, defaultPrivacy
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE,
		password TEXT,
		username TEXT UNIQUE,
		role TEXT DEFAULT 'user',
		defaultPrivacy INTEGER DEFAULT 0
	);`

	// Table des publications
	// Chaque post a un auteur (username), un contenu et un flag de confidentialité
	postTable := `
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		author TEXT,
		content TEXT,
		isPrivate INTEGER DEFAULT 0
	);`

	// Table des messages privés
	// Messages échangés entre deux utilisateurs (sendID et receiveID)
	messageTable := `
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sendID INTEGER,
		receiveID INTEGER,
		content TEXT,
		FOREIGN KEY (sendID) REFERENCES users(id),
		FOREIGN KEY (receiveID) REFERENCES users(id)
	);`

	// Table des relations d'amitié
	// Relation bidirectionnelle: si A est ami avec B, alors B est ami avec A
	// UNIQUE(userId, friendId) empêche les doublons
	friendsTable := `
	CREATE TABLE IF NOT EXISTS friends (
		userId INTEGER,
		friendId INTEGER,
		UNIQUE(userId, friendId)
	);`

	// Table des demandes d'ami
	// Gestion des demandes avec statut: pending, accepted, rejected
	// UNIQUE(fromUserId, toUserId) empêche les demandes dupliquées dans le même sens
	friendRequestsTable := `
	CREATE TABLE IF NOT EXISTS friend_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		fromUserId INTEGER,
		toUserId INTEGER,
		status TEXT DEFAULT 'pending',
		UNIQUE(fromUserId, toUserId),
		FOREIGN KEY (fromUserId) REFERENCES users(id),
		FOREIGN KEY (toUserId) REFERENCES users(id)
	);`

	// Exécuter les requêtes de création de tables
	if _, err := DB.Exec(userTable); err != nil {
		log.Fatal("Erreur création table users :", err)
	}

	if _, err := DB.Exec(postTable); err != nil {
		log.Fatal("Erreur création table posts :", err)
	}

	if _, err := DB.Exec(messageTable); err != nil {
		log.Fatal("Erreur création table messages :", err)
	}

	if _, err := DB.Exec(friendsTable); err != nil {
		log.Fatal("Erreur création table friends :", err)
	}

	if _, err := DB.Exec(friendRequestsTable); err != nil {
		log.Fatal("Erreur création table friend_requests :", err)
	}

	// Migrations: ajouter les colonnes si elles n'existent pas
	// Ces commandes échouent silencieusement si la colonne existe déjà
	DB.Exec("ALTER TABLE users ADD COLUMN role TEXT DEFAULT 'user'")
	DB.Exec("ALTER TABLE users ADD COLUMN defaultPrivacy INTEGER DEFAULT 0")
	DB.Exec("ALTER TABLE posts ADD COLUMN isPrivate INTEGER DEFAULT 0")
}

// seedTestUsers insère des utilisateurs de test dans la base de données
// Cette fonction ne fait rien si la table users contient déjà des enregistrements
// Crée deux comptes:
//   - user/user (rôle: user)
//   - admin/admin (rôle: admin)
//
// ⚠️ Les mots de passe sont stockés en texte clair pour simplifier (pas sécurisé pour la production)
func seedTestUsers() {
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil || count > 0 {
		return // Table non vide, ne rien faire
	}

	// Liste des utilisateurs de test à créer
	testUsers := []struct {
		username string
		password string
		email    string
		role     string
	}{
		{"user", "user", "user@example.com", "user"},
		{"admin", "admin", "admin@example.com", "admin"},
	}

	// Insérer chaque utilisateur de test dans la base de données
	for _, u := range testUsers {
		_, err = DB.Exec("INSERT INTO users (username, email, password, role) VALUES (?, ?, ?, ?)",
			u.username, u.email, u.password, u.role)
		if err != nil {
			log.Println("Erreur insertion utilisateur de test", u.username, ":", err)
			continue
		}

		log.Println("✓ Utilisateur de test créé:", u.username)
	}
}

// ============================================================================
// HANDLERS D'AUTHENTIFICATION
// ============================================================================

// handleGetUsers récupère la liste de tous les utilisateurs avec leurs mots de passe
// ⚠️ Cette route est destinée au debug/tests uniquement car elle expose les mots de passe
// Ne devrait PAS être utilisée en production
func handleGetUsers(c *gin.Context) {
	rows, err := DB.Query("SELECT id, username, email, role, password FROM users ORDER BY id")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture utilisateurs"})
		return
	}
	defer rows.Close()

	var users []UserDebug
	for rows.Next() {
		var u UserDebug
		err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lecture utilisateur"})
			return
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, users)
}

// handleRegister gère la création d'un nouveau compte utilisateur
// Body: { username, password, email? }
// Processus:
//  1. Valide que username et password sont fournis
//  2. Vérifie que le username n'est pas déjà utilisé
//  3. Génère un email par défaut si non fourni (username@local.app)
//  4. Vérifie que l'email n'est pas déjà utilisé
//  5. Crée l'utilisateur avec le rôle "user" par défaut
//
// ⚠️ Le mot de passe est stocké en texte clair (non sécurisé pour la production)
func handleRegister(c *gin.Context) {
	var req AuthRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Requête invalide"})
		return
	}

	if req.Username == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username et password requis"})
		return
	}

	log.Println("Enregistrement pour:", req.Username)

	// Vérifier si le username existe déjà
	var existingUsername string
	err := DB.QueryRow("SELECT username FROM users WHERE username = ?", req.Username).Scan(&existingUsername)
	if err == nil {
		// L'utilisateur existe déjà
		log.Println("Username déjà utilisé:", req.Username)
		c.JSON(http.StatusConflict, gin.H{"error": "Ce username est déjà utilisé"})
		return
	} else if err != sql.ErrNoRows {
		// Erreur de requête
		log.Println("Erreur vérification username:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur serveur"})
		return
	}

	// Si l'email est vide, générer un email unique basé sur le username
	email := req.Email
	if email == "" || email == " " {
		email = req.Username + "@local.app"
	}

	// Vérifier si cet email existe déjà
	var existingEmail string
	err = DB.QueryRow("SELECT email FROM users WHERE email = ?", email).Scan(&existingEmail)
	if err == nil {
		// L'email existe déjà
		log.Println("Email déjà utilisé:", email)
		c.JSON(http.StatusConflict, gin.H{"error": "Cet email est déjà utilisé"})
		return
	} else if err != sql.ErrNoRows {
		// Erreur de requête
		log.Println("Erreur vérification email:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur serveur"})
		return
	}

	// Insérer dans la DB (sans hash, texte clair)
	result, err := DB.Exec("INSERT INTO users (username, email, password, role) VALUES (?, ?, ?, ?)",
		req.Username, email, req.Password, "user")
	if err != nil {
		log.Println("Erreur insertion utilisateur:", req.Username, "Erreur:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création du compte"})
		return
	}

	id, _ := result.LastInsertId()
	user := User{
		ID:       int(id),
		Username: req.Username,
		Email:    email,
		Role:     "user",
	}

	log.Println("✓ Utilisateur créé:", req.Username, "ID:", id)

	c.JSON(http.StatusCreated, AuthResponse{
		User:  user,
		Token: "demo-token", // À remplacer par JWT plus tard
	})
}

// handleLogin gère l'authentification d'un utilisateur
// Body: { username, password }
// Processus:
//  1. Valide que username et password sont fournis
//  2. Recherche l'utilisateur dans la base de données
//  3. Compare le mot de passe fourni avec celui stocké (comparaison en texte clair)
//  4. Retourne les informations de l'utilisateur et un token si succès
//
// ⚠️ Le token est simplifié ("demo-token"), à remplacer par JWT en production
func handleLogin(c *gin.Context) {
	var req AuthRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Requête invalide"})
		return
	}

	if req.Username == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username et password requis"})
		return
	}

	log.Println("Tentative login pour:", req.Username)

	// Récupérer l'utilisateur
	var user User
	var storedPassword string
	err := DB.QueryRow("SELECT id, username, email, role, password FROM users WHERE username = ?", req.Username).
		Scan(&user.ID, &user.Username, &user.Email, &user.Role, &storedPassword)
	if err != nil {
		log.Println("Utilisateur non trouvé:", req.Username, "Erreur:", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Identifiants invalides"})
		return
	}

	log.Println("Utilisateur trouvé:", req.Username)

	// Comparer les mots de passe en texte clair
	if req.Password != storedPassword {
		log.Println("Mot de passe incorrect pour:", req.Username)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Identifiants invalides"})
		return
	}

	log.Println("✓ Login réussi pour:", req.Username)

	c.JSON(http.StatusOK, AuthResponse{
		User:  user,
		Token: "demo-token", // À remplacer par JWT plus tard
	})
}
