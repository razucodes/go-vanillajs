import { API } from "../services/API.js";
import { MovieItemComponent } from "./MovieItem.js";

export class HomePage extends HTMLElement {
  async render() {
    const [topMovies, randomMovies] = await Promise.all([
      API.getTopMovies(),
      API.getRandomMovies(),
    ]);
    renderMoviesInList(topMovies, this.querySelector("#top-10 ul"));
    renderMoviesInList(randomMovies, this.querySelector("#random ul"));
  }

  connectedCallback() {
    const template = document.getElementById("template-home");
    const content = template.content.cloneNode(true);
    this.appendChild(content);
    this.render();
  }
}

function renderMoviesInList(movies, ul) {
  ul.innerHTML = "";
  (movies ?? []).forEach((movie) => {
    const li = document.createElement("li");
    li.appendChild(new MovieItemComponent(movie));
    ul.appendChild(li);
  });
}

customElements.define("home-page", HomePage);
