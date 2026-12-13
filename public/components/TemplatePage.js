// A page that only shows one <template> from index.html.
export function templatePage(templateId) {
    return class extends HTMLElement {
        connectedCallback() {
            const template = document.getElementById(templateId);
            this.appendChild(template.content.cloneNode(true));
            this.querySelector("input")?.focus();
        }
    };
}
