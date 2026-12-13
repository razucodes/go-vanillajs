import API from "../services/API.js";

export default class MovieDetailsPage extends HTMLElement {
    movie = null;

    async render(id) {
        try {
            this.movie = await API.getMovieById(id);
        } catch (e) {
            console.error(e);
            app.showError("We couldn't load this movie");
            return;
        }
        if (!this.movie) return;
        const movie = this.movie;

        this.querySelector("h2").textContent = movie.title;
        this.querySelector("h3").textContent = movie.tagline ?? "";
        this.querySelector("header img").src = movie.poster_url ?? "";
        this.querySelector("#trailer").dataset.url = movie.trailer_url ?? "";
        this.querySelector("#overview").textContent = movie.overview ?? "";

        const metadata = this.querySelector("#metadata");
        metadata.innerHTML = "";
        [
            ["Release Date", movie.release_year],
            ["Score", movie.score != null ? `${movie.score} / 10` : "-"],
            ["Original language", movie.language ?? "-"],
        ].forEach(([label, value]) => {
            const dt = document.createElement("dt");
            dt.textContent = label;
            const dd = document.createElement("dd");
            dd.textContent = value;
            metadata.append(dt, dd);
        });

        const ulGenres = this.querySelector("#genres");
        ulGenres.innerHTML = "";
        (movie.genres ?? []).forEach(genre => {
            const li = document.createElement("li");
            li.textContent = genre.name;
            ulGenres.appendChild(li);
        });

        const ulCast = this.querySelector("#cast");
        ulCast.innerHTML = "";
        (movie.casting ?? []).forEach(actor => {
            const img = document.createElement("img");
            img.src = actor.image_url ?? "/images/generic_actor.jpg";
            img.alt = `Picture of ${actor.first_name} ${actor.last_name}`;
            img.loading = "lazy";
            const p = document.createElement("p");
            p.textContent = `${actor.first_name} ${actor.last_name}`;
            const li = document.createElement("li");
            li.append(img, p);
            ulCast.appendChild(li);
        });
    }

    connectedCallback() {
        const template = document.getElementById("template-movie-details");
        this.appendChild(template.content.cloneNode(true));

        this.querySelector("#btnFavorites").addEventListener("click", () => {
            if (this.movie) app.saveToCollection(this.movie.id, "favorite");
        });
        this.querySelector("#btnWatchlist").addEventListener("click", () => {
            if (this.movie) app.saveToCollection(this.movie.id, "watchlist");
        });

        this.render(this.params[0]);
    }
}

customElements.define("movie-details-page", MovieDetailsPage);
