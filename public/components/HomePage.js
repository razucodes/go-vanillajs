import { API } from "../services/API.js";
import { renderMoviesInList } from "./MovieItem.js";

export default class HomePage extends HTMLElement {
  async render() {
    try {
      const [topMovies, randomMovies] = await Promise.all([
        API.getTopMovies(),
        API.getRandomMovies(),
      ]);
      renderMoviesInList(topMovies, this.querySelector("#top-10 ul"));
      renderMoviesInList(randomMovies, this.querySelector("#random ul"));
    } catch (e) {
      console.error(e);
      app.showError("We couldn't load the movies", false);
    }
  }

  connectedCallback() {
    const template = document.getElementById("template-home");
    this.appendChild(template.content.cloneNode(true));
    this.render();
  }
}

customElements.define("home-page", HomePage);
