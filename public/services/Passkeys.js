import Store from "./Store.js";

async function post(url, body, auth = false) {
    const headers = { "Content-Type": "application/json" };
    if (auth && Store.jwt) headers["Authorization"] = `Bearer ${Store.jwt}`;
    const response = await fetch(url, {
        method: "POST",
        credentials: "same-origin",
        headers,
        body: JSON.stringify(body)
    });
    if (!response.ok) {
        throw new Error((await response.text()).trim() || response.statusText);
    }
    return await response.json();
}

export const Passkeys = {
    register: async () => {
        try {
            // Get registration options with the challenge
            const options = await post("/api/passkey/registration-begin", {}, true);
            // The browser shows its passkey dialog and creates a new key pair
            const attestation = await SimpleWebAuthnBrowser.startRegistration({ optionsJSON: options.publicKey });
            // Send the public key back for verification and storage
            await post("/api/passkey/registration-end", attestation, true);
            app.showMessage("Passkey saved", "Your passkey was saved. You can use it next time to log in.");
        } catch (e) {
            app.showError("We couldn't save the passkey: " + e.message, false);
        }
    },
    authenticate: async (email) => {
        try {
            // Get the login challenge for this account's passkeys
            const options = await post("/api/passkey/authentication-begin", { email });
            // The browser asks the user to unlock the passkey and signs the challenge
            const assertion = await SimpleWebAuthnBrowser.startAuthentication({ optionsJSON: options.publicKey });
            const result = await post("/api/passkey/authentication-end", assertion);
            if (result.success) {
                Store.jwt = result.jwt;
                app.Router.go("/account/");
            } else {
                app.showError(result.message, false);
            }
        } catch (e) {
            console.error(e);
            app.showError("We couldn't log you in with a passkey: " + e.message, false);
        }
    }
};
