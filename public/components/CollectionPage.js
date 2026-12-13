import { renderMoviesInList } from "./MovieItem.js";

export class CollectionPage extends HTMLElement {
    constructor(endpoint, title) {
        super();
        this.endpoint = endpoint;
        this.pageTitle = title;
    }

    async render() {
        try {
            const movies = await this.endpoint();
            if (movies === null) return; // login expired, already redirected
            renderMoviesInList(movies, this.querySelector("ul"));
        } catch (e) {
            console.error(e);
            app.showError(`We couldn't load your ${this.pageTitle.toLowerCase()}`, false);
        }
    }

    connectedCallback() {
        const template = document.getElementById("template-collection");
        this.appendChild(template.content.cloneNode(true));
        this.querySelector("h2").textContent = this.pageTitle;
        this.render();
    }
}
