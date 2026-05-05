package main

import (
	"log"
	"net/http"

	"github.com/Carlosaac23/go-cinema-booking/internal/adapters/redis"
	"github.com/Carlosaac23/go-cinema-booking/internal/booking"
	"github.com/Carlosaac23/go-cinema-booking/internal/utils"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /movies", listMovies)
	mux.Handle("GET /", http.FileServer(http.Dir("static")))

	store := booking.NewRedisStore(redis.NewClient("localhost:6379"))
	svc := booking.NewService(store)

	bookingHandler := booking.NewHandler(svc)

	mux.HandleFunc("GET /movies/{movieID}/seats", bookingHandler.ListSeats)
	mux.HandleFunc("POST /movies/{movieID}/seats/{seatID}/hold", bookingHandler.HoldSeat)

	mux.HandleFunc("PUT /sessions/{sessionID}/confirm", bookingHandler.ComfirmSession)
	mux.HandleFunc("DELETE /sessions/{sessionID}", bookingHandler.ReleaseSession)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

var movies = []movieResponse{
	{ID: "Inception", Title: "Inception", Rows: 5, SeatsPerRow: 8},
	{ID: "Dune", Title: "Dune", Rows: 4, SeatsPerRow: 6},
	{ID: "Interstellar", Title: "Insterstellar", Rows: 6, SeatsPerRow: 8},
	{ID: "Toy Story 5", Title: "Toy Story 5", Rows: 4, SeatsPerRow: 6},
}

func listMovies(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, movies)
}

type movieResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Rows        int    `json:"rows"`
	SeatsPerRow int    `json:"seats_per_row"`
}
