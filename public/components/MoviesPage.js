import { API } from "../services/API.js";
import { renderMoviesInList } from "./MovieItem.js";

export default class MoviesPage extends HTMLElement {
    async render(query) {
        const urlParams = new URLSearchParams(window.location.search);
        const order = urlParams.get("order") ?? "";
        const genre = urlParams.get("genre") ?? "";

        try {
            const [movies] = await Promise.all([
                API.searchMovies(query, order, genre),
                this.loadGenres(),
            ]);
            renderMoviesInList(movies, this.querySelector("#movies-result"),
                "There are no movies with your search");
        } catch (e) {
            console.error(e);
            app.showError("We couldn't search the movies", false);
            return;
        }

        if (order) this.querySelector("#order").value = order;
        if (genre) this.querySelector("#filter").value = genre;
    }

    async loadGenres() {
        const genres = await API.getGenres();
        const select = this.querySelector("#filter");
        select.innerHTML = `<option value="">Filter by Genre</option>`;
        (genres ?? []).forEach(genre => {
            const option = document.createElement("option");
            option.value = genre.id;
            option.textContent = genre.name;
            select.appendChild(option);
        });
    }

    connectedCallback() {
        const template = document.getElementById("template-movies");
        this.appendChild(template.content.cloneNode(true));

        const query = new URLSearchParams(window.location.search).get("q");
        if (query) {
            this.querySelector("h2").textContent = `'${query}' movies`;
            document.querySelector("input[type=search]").value = query;
            this.render(query);
        } else {
            app.showError("Enter something to search for");
        }
    }
}

customElements.define("movies-page", MoviesPage);
