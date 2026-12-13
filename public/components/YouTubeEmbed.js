export class YouTubeEmbed extends HTMLElement {
    static get observedAttributes() {
        return ["data-url"];
    }

    attributeChangedCallback(name, oldValue, newValue) {
        if (name !== "data-url") return;
        this.innerHTML = "";
        let videoId = null;
        try {
            videoId = new URL(newValue).searchParams.get("v");
        } catch {
            // empty or invalid URL: no trailer
        }
        if (!videoId) return;

        const iframe = document.createElement("iframe");
        iframe.width = "100%";
        iframe.height = "300";
        iframe.src = `https://www.youtube.com/embed/${encodeURIComponent(videoId)}`;
        iframe.title = "YouTube video player";
        iframe.allow = "accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share";
        iframe.referrerPolicy = "strict-origin-when-cross-origin";
        iframe.allowFullscreen = true;
        iframe.style.border = "0";
        this.appendChild(iframe);
    }
}

customElements.define("youtube-embed", YouTubeEmbed);
