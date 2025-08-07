package main

import (
	"context"
	"encoding/json"
	"github.com/davidzaya/internal/db"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"net/http"
	"os"
	"time"
)

type Book struct {
	Id     int    `json:"id"`
	Name   string `json:"name"`
	Author string `json:"author_name"`
	Year   string `json:"year"`
}

func DatabaseConnect(log *zerolog.Logger) *pgxpool.Pool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		log.Fatal().Msg("DATABASE_URL environment variable not set")
	}
	pool, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		log.Fatal().Err(err).Msg("Error connecting to database")
		return nil
	}
	err = pool.Ping(ctx)
	if err != nil {
		log.Fatal().Err(err).Msg("Error pinging database")
		return nil
	}
	log.Info().Msg("Successfully connected to database")
	return pool
}
func main() {
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).
		With().Timestamp().Logger()

	err := godotenv.Load()
	if err != nil {
		logger.Fatal().Err(err).Msg("Error loading .env file")
		return
	}
	connect := DatabaseConnect(&logger)
	store := db.NewStore(connect)

	router := mux.NewRouter()
	//books := make([]Book, 0, 10)
	router.HandleFunc("/api/v1", func(w http.ResponseWriter, r *http.Request) {
		var book Book
		err := json.NewDecoder(r.Body).Decode(&book)
		if err != nil {
			logger.Error().Err(err).Msg("error decoding body")
			w.Write([]byte(err.Error()))
			return
		}
		//book.Id = len(books) + 1
		//books = append(books, book)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		createBook, err := store.CreateBook(ctx, db.CreateBookParams{
			Name:   book.Name,
			Author: book.Author,
			Year:   book.Year,
		})
		if err != nil {
			logger.Error().Err(err).Msg("error creating book")
			return
		}

		err = json.NewEncoder(w).Encode(createBook)
		if err != nil {
			logger.Error().Err(err).Msg("error encoding body")
			return
		}
	}).Methods("POST")

	router.HandleFunc("/api/v1", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		book, err := store.GetBook(ctx)
		if err != nil {
			logger.Error().Err(err).Msg("error getting book")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		err = json.NewEncoder(w).Encode(book)
		if err != nil {
			logger.Error().Err(err).Msg("error encoding body")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Write([]byte("Success"))
	}).Methods("GET")

	logger.Info().
		Msg("starting server at http://localhost:8080/api/v1")
	err = http.ListenAndServe(":8080", router)
	if err != nil {
		logger.Fatal().Err(err).Msg("error starting server")
		return
	}
}
