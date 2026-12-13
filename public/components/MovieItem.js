export class MovieItemComponent extends HTMLElement {
  constructor(movie) {
    super();
    this.movie = movie;
  }

  connectedCallback() {
    const img = document.createElement("img");
    img.src = this.movie.poster_url ?? "/images/generic_actor.jpg";
    img.alt = `${this.movie.title} Poster`;
    img.loading = "lazy";

    const p = document.createElement("p");
    p.textContent = `${this.movie.title} (${this.movie.release_year})`;

    const article = document.createElement("article");
    article.append(img, p);

    const a = document.createElement("a");
    a.href = `/movies/${this.movie.id}`;
    a.className = "navlink";
    a.appendChild(article);

    this.appendChild(a);
  }
}

customElements.define("movie-item", MovieItemComponent);

// Fills a <ul> with movie items, or shows a message when there are none.
export function renderMoviesInList(movies, ul, emptyMessage = "There are no movies") {
  ul.innerHTML = "";
  if (!movies || movies.length === 0) {
    const h3 = document.createElement("h3");
    h3.textContent = emptyMessage;
    ul.appendChild(h3);
    return;
  }
  movies.forEach(movie => {
    const li = document.createElement("li");
    li.appendChild(new MovieItemComponent(movie));
    ul.appendChild(li);
  });
}
