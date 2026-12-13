import { routes } from "./Routes.js";
import Store from "./Store.js";

function findPage(routePath) {
    for (const r of routes) {
        if (typeof r.path === "string" && r.path === routePath) {
            return { route: r, params: [] };
        }
        if (r.path instanceof RegExp) {
            const match = r.path.exec(routePath);
            if (match) return { route: r, params: match.slice(1) };
        }
    }
    return null;
}

const Router = {
    init: () => {
        // Delegate, so links added later (inside page templates) work too
        document.addEventListener("click", event => {
            const a = event.target.closest("a.navlink");
            if (!a || event.ctrlKey || event.metaKey || event.shiftKey) return;
            event.preventDefault();
            Router.go(a.getAttribute("href"));
        });
        window.addEventListener("popstate", () => {
            Router.go(location.pathname + location.search, false);
        });
        // Process initial URL
        Router.go(location.pathname + location.search, false);
    },
    go: (route, addToHistory = true) => {
        const routePath = route.split("?")[0];
        const found = findPage(routePath);

        if (found?.route.loggedIn && !Store.loggedIn) {
            Router.go("/account/login", addToHistory);
            return;
        }
        if (addToHistory) {
            history.pushState(null, "", route);
        }

        let pageElement;
        if (found) {
            pageElement = new found.route.component();
            pageElement.params = found.params;
        } else {
            pageElement = document.createElement("h1");
            pageElement.textContent = "Page not found";
        }

        const main = document.querySelector("main");
        function updatePage() {
            main.innerHTML = "";
            main.appendChild(pageElement);
            window.scrollTo(0, 0);
        }

        if (!document.startViewTransition) {
            updatePage();
        } else {
            const oldPage = main.firstElementChild;
            if (oldPage) oldPage.style.viewTransitionName = "old";
            pageElement.style.viewTransitionName = "new";
            document.startViewTransition(() => updatePage());
        }
    }
};

export default Router;
