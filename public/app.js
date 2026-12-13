import "./components/AnimatedLoading.js";
import "./components/YouTubeEmbed.js";
import API from "./services/API.js";
import Router from "./services/Router.js";
import Store from "./services/Store.js";
import { Passkeys } from "./services/Passkeys.js";

function showDialog(title, message) {
    const modal = document.getElementById("alert-modal");
    modal.querySelector("h3").textContent = title;
    modal.querySelector("p").textContent = message;
    if (!modal.open) modal.showModal();
}

window.app = {
    API,
    Router,
    Store,
    search: (event) => {
        event.preventDefault();
        const keywords = document.querySelector("input[type=search]").value.trim();
        if (keywords.length > 1) {
            app.Router.go(`/movies?q=${encodeURIComponent(keywords)}`);
        }
    },
    searchOrderChange: (order) => app.updateSearch({ order }),
    searchFilterChange: (genre) => app.updateSearch({ genre }),
    updateSearch: (changes) => {
        const urlParams = new URLSearchParams(window.location.search);
        for (const [key, value] of Object.entries(changes)) {
            urlParams.set(key, value);
        }
        app.Router.go(`/movies?${urlParams.toString()}`);
    },
    showError: (message = "There was an error loading the page", goToHome = true) => {
        showDialog("Error", message);
        if (goToHome) app.Router.go("/");
    },
    showMessage: (title, message) => {
        showDialog(title, message);
    },
    closeError: () => {
        document.getElementById("alert-modal").close();
    },
    register: async (event) => {
        event.preventDefault();
        const errors = [];
        const name = document.getElementById("register-name").value.trim();
        const email = document.getElementById("register-email").value.trim();
        const password = document.getElementById("register-password").value;
        const passwordConfirm = document.getElementById("register-password-confirm").value;

        if (name.length < 4) errors.push("Enter your complete name");
        if (email.length < 8) errors.push("Enter your complete email");
        if (password.length < 6) errors.push("Enter a password with at least 6 characters");
        if (password !== passwordConfirm) errors.push("Passwords don't match");
        if (errors.length > 0) {
            app.showError(errors.join(". "), false);
            return;
        }
        app.finishLogin(await API.register(name, email, password));
    },
    login: async (event) => {
        event.preventDefault();
        const errors = [];
        const email = document.getElementById("login-email").value.trim();
        const password = document.getElementById("login-password").value;

        if (email.length < 8) errors.push("Enter your complete email");
        if (password.length < 6) errors.push("Enter a password with at least 6 characters");
        if (errors.length > 0) {
            app.showError(errors.join(". "), false);
            return;
        }
        app.finishLogin(await API.authenticate(email, password));
    },
    finishLogin: (response) => {
        if (response?.success) {
            app.Store.jwt = response.jwt;
            app.Router.go("/account/");
        } else {
            app.showError(response?.message ?? "We couldn't log you in", false);
        }
    },
    logout: () => {
        app.Store.jwt = null;
        app.Router.go("/");
    },
    saveToCollection: async (movie_id, collection) => {
        if (!app.Store.loggedIn) {
            app.Router.go("/account/login");
            return;
        }
        try {
            const response = await API.saveToCollection(movie_id, collection);
            if (response.success) {
                app.Router.go(collection === "favorite" ? "/account/favorites" : "/account/watchlist");
            } else {
                app.showError("We couldn't save the movie.", false);
            }
        } catch (e) {
            console.error(e);
            app.showError("We couldn't save the movie.", false);
        }
    },
    addPasskey: async () => {
        await Passkeys.register();
    },
    loginWithPasskey: async () => {
        const email = document.getElementById("login-email").value.trim();
        if (email.length < 4) {
            app.showError("To use a passkey, enter your email address first", false);
        } else {
            await Passkeys.authenticate(email);
        }
    },
};

window.addEventListener("DOMContentLoaded", () => {
    app.Router.init();
});
