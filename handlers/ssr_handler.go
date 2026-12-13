package handlers

import (
	"errors"
	"fmt"
	"html"
	"net/http"
	"os"
	"strconv"
	"strings"

	"razucodes.com/movieshub/data"
	"razucodes.com/movieshub/logger"
	"razucodes.com/movieshub/models"
)

// SSRMovieDetailsHandler serves /movies/{id} with the movie details already
// rendered inside <main>, so the page has content before any JavaScript runs.
func SSRMovieDetailsHandler(movieRepo data.MovieStorage, log *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/movies/"))
		if err != nil {
			http.Error(w, "Invalid movie ID", http.StatusBadRequest)
			return
		}

		movie, err := movieRepo.GetMovieByID(id)
		if err != nil {
			if errors.Is(err, data.ErrMovieNotFound) {
				http.Error(w, "Movie not found", http.StatusNotFound)
			} else {
				log.Error("Error fetching movie", err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		page, err := renderMovieDetails(movie)
		if err != nil {
			log.Error("Error rendering movie details", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(page))
	}
}

func str(s *string) string {
	if s == nil {
		return ""
	}
	return html.EscapeString(*s)
}

func renderMovieDetails(movie models.Movie) (string, error) {
	htmlContent, err := os.ReadFile("./public/index.html")
	if err != nil {
		return "", err
	}

	var genres strings.Builder
	for _, genre := range movie.Genres {
		fmt.Fprintf(&genres, `<li>%s</li>`, html.EscapeString(genre.Name))
	}

	var cast strings.Builder
	for _, actor := range movie.Casting {
		imageURL := "/images/generic_actor.jpg"
		if actor.ImageURL != nil {
			imageURL = *actor.ImageURL
		}
		fmt.Fprintf(&cast, `<li><img src="%s" alt="Picture of %s"><p>%s %s</p></li>`,
			html.EscapeString(imageURL),
			html.EscapeString(actor.LastName),
			html.EscapeString(actor.FirstName),
			html.EscapeString(actor.LastName))
	}

	score := "-"
	if movie.Score != nil {
		score = fmt.Sprintf("%.1f", *movie.Score)
	}

	mainContent := fmt.Sprintf(`<main>
    <article id="movie">
        <h2>%s</h2>
        <h3>%s</h3>
        <header>
            <img src="%s" alt="Poster">
            <youtube-embed id="trailer" data-url="%s"></youtube-embed>
            <section id="actions">
                <dl id="metadata">
                    <dt>Release Date</dt>
                    <dd>%d</dd>
                    <dt>Score</dt>
                    <dd>%s / 10</dd>
                    <dt>Original language</dt>
                    <dd>%s</dd>
                </dl>
                <button id="btnFavorites">Add to Favorites</button>
                <button id="btnWatchlist">Add to Watchlist</button>
            </section>
        </header>
        <ul id="genres">%s</ul>
        <p id="overview">%s</p>
        <ul id="cast">%s</ul>
    </article>
</main>`,
		html.EscapeString(movie.Title),
		str(movie.Tagline),
		str(movie.PosterURL),
		str(movie.TrailerURL),
		movie.ReleaseYear,
		score,
		str(movie.Language),
		genres.String(),
		str(movie.Overview),
		cast.String())

	page := strings.Replace(string(htmlContent), "<main></main>", mainContent, 1)
	return page, nil
}
