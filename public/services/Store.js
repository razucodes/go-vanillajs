const Store = {
    jwt: localStorage.getItem("jwt"),
    get loggedIn() {
        return this.jwt !== null;
    }
};

const proxiedStore = new Proxy(Store, {
    set: (target, prop, value) => {
        if (prop === "jwt") {
            target.jwt = value || null;
            if (target.jwt) {
                localStorage.setItem("jwt", target.jwt);
            } else {
                localStorage.removeItem("jwt");
            }
        }
        return true;
    }
});

export default proxiedStore;
