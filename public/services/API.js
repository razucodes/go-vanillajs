import Store from "./Store.js";

function authHeaders() {
    return Store.jwt ? { "Authorization": `Bearer ${Store.jwt}` } : {};
}

// Reads a JSON body, or wraps a plain-text error from the server.
async function readBody(response) {
    const text = await response.text();
    try {
        return JSON.parse(text);
    } catch {
        return { success: false, message: text.trim() || response.statusText };
    }
}

// The login expired or is invalid: forget it and ask the user to log in again.
function handleUnauthorized() {
    Store.jwt = null;
    app.Router.go("/account/login");
}

export const API = {
    baseURL: "/api/",
    getTopMovies: async () => {
        return await API.fetch("movies/top");
    },
    getRandomMovies: async () => {
        return await API.fetch("movies/random");
    },
    getMovieById: async (id) => {
        return await API.fetch(`movies/${id}`);
    },
    searchMovies: async (q, order, genre) => {
        return await API.fetch("movies/search", { q, order, genre });
    },
    getGenres: async () => {
        return await API.fetch("genres");
    },
    register: async (name, email, password) => {
        return await API.send("account/register/", { name, email, password });
    },
    authenticate: async (email, password) => {
        return await API.send("account/authenticate/", { email, password });
    },
    getFavorites: async () => {
        return await API.fetch("account/favorites/");
    },
    getWatchlist: async () => {
        return await API.fetch("account/watchlist/");
    },
    saveToCollection: async (movie_id, collection) => {
        return await API.send("account/save-to-collection/", { movie_id, collection });
    },
    send: async (service, args) => {
        const response = await fetch(API.baseURL + service, {
            method: "POST",
            headers: { "Content-Type": "application/json", ...authHeaders() },
            body: JSON.stringify(args)
        });
        return await readBody(response);
    },
    // Returns the parsed JSON, or null if the user had to log in again.
    // Throws when the request fails, so callers can show an error.
    fetch: async (service, args) => {
        const queryString = args ? "?" + new URLSearchParams(args).toString() : "";
        const response = await fetch(API.baseURL + service + queryString, {
            headers: authHeaders()
        });
        if (response.status === 401) {
            handleUnauthorized();
            return null;
        }
        if (!response.ok) {
            throw new Error(`${service}: ${response.status} ${response.statusText}`);
        }
        return await response.json();
    }
};

export default API;
