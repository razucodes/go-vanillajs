export class MovieItemComponent extends HTMLElement {
  constructor(movie) {
    super();
    this.movie = movie;
  }

  connectedCallback() {
    const img = document.createElement("img");
    img.src = this.movie.poster_url ?? "images/generic_actor.jpg";
    img.alt = `${this.movie.title} Poster`;

    const p = document.createElement("p");
    p.textContent = `${this.movie.title} (${this.movie.release_year})`;

    const a = document.createElement("a");
    a.href = `/movies/${this.movie.id}`;
    a.append(img, p);

    this.appendChild(a);
  }
}

customElements.define("movie-item", MovieItemComponent);
