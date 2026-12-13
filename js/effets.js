/* Anime Explorer — effets visuels uniquement.
   Ce fichier ne touche ni aux données, ni aux favoris, ni aux événements de app.js :
   il ajoute seulement des classes, des variables CSS et des éléments décoratifs. */
(function(){
    "use strict";

    const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const root = document.documentElement;

    /* Lien actif dans la barre du haut */
    const path = window.location.pathname === "/index.html" ? "/" : window.location.pathname;
    document.querySelectorAll(".top-bar-actions a").forEach(link=>{
        if(link.getAttribute("href") === path) link.setAttribute("aria-current","page");
    });

    /* Titre : calques glitch + effet de « décodage » au chargement */
    const title = document.querySelector("h1");
    if(title){
        const finalText = title.textContent.trim();
        title.dataset.text = finalText;

        if(!reduceMotion){
            const glyphs = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789#$%&@<>/\\";
            const duration = 900;
            const start = performance.now();
            title.classList.add("fx-decoding");

            const step = now=>{
                const progress = Math.min((now - start) / duration,1);
                const revealed = Math.floor(progress * finalText.length);
                let text = "";
                for(let i = 0; i < finalText.length; i++){
                    const char = finalText[i];
                    text += i < revealed || char === " "
                        ? char
                        : glyphs[Math.floor(Math.random() * glyphs.length)];
                }
                title.textContent = text;

                if(progress < 1){
                    requestAnimationFrame(step);
                }else{
                    title.textContent = finalText;
                    title.classList.remove("fx-decoding");
                }
            };
            requestAnimationFrame(step);
        }
    }

    if(reduceMotion) return;

    /* Halo violet qui suit la souris */
    let pointerFrame = 0;
    window.addEventListener("pointermove",event=>{
        if(pointerFrame) return;
        pointerFrame = requestAnimationFrame(()=>{
            root.style.setProperty("--mx",event.clientX + "px");
            root.style.setProperty("--my",event.clientY + "px");
            pointerFrame = 0;
        });
    },{passive:true});

    /* Inclinaison 3D des cartes (cartes créées dynamiquement par app.js : délégation) */
    const cardSelector = ".anime-item, .card";
    const maxTilt = 8;

    document.addEventListener("pointermove",event=>{
        if(event.pointerType !== "mouse") return;
        const card = event.target.closest(cardSelector);
        if(!card) return;
        const box = card.getBoundingClientRect();
        const x = (event.clientX - box.left) / box.width - .5;
        const y = (event.clientY - box.top) / box.height - .5;
        card.style.setProperty("--ry",(x * maxTilt).toFixed(2) + "deg");
        card.style.setProperty("--rx",(-y * maxTilt).toFixed(2) + "deg");
    },{passive:true});

    document.addEventListener("pointerout",event=>{
        const card = event.target.closest(cardSelector);
        if(!card || card.contains(event.relatedTarget)) return;
        card.style.removeProperty("--rx");
        card.style.removeProperty("--ry");
    });

    /* Onde jaune au clic sur les boutons */
    document.addEventListener("pointerdown",event=>{
        const button = event.target.closest("button");
        if(!button) return;
        const box = button.getBoundingClientRect();
        const size = Math.max(box.width,box.height);
        const ripple = document.createElement("span");
        ripple.className = "fx-ripple";
        ripple.setAttribute("aria-hidden","true");
        ripple.style.width = ripple.style.height = size + "px";
        ripple.style.left = (event.clientX - box.left - size / 2) + "px";
        ripple.style.top = (event.clientY - box.top - size / 2) + "px";
        button.appendChild(ripple);
        ripple.addEventListener("animationend",()=>ripple.remove(),{once:true});
    },{passive:true});

    /* Apparition des cartes et blocs quand ils entrent à l'écran */
    if(!("IntersectionObserver" in window) || !("MutationObserver" in window)) return;

    const revealSelector = ".anime-item, .card, .stat-box, .anime-section";
    const revealObserver = new IntersectionObserver(entries=>{
        entries.forEach(entry=>{
            if(!entry.isIntersecting) return;
            entry.target.classList.add("fx-in");
            revealObserver.unobserve(entry.target);
        });
    },{threshold:.08});

    const prepare = element=>{
        if(element.classList.contains("fx-reveal")) return;
        element.classList.add("fx-reveal");
        revealObserver.observe(element);
    };

    const scan = node=>{
        if(node.nodeType !== Node.ELEMENT_NODE) return;
        if(node.matches(revealSelector)) prepare(node);
        node.querySelectorAll(revealSelector).forEach(prepare);
    };

    scan(document.body);
    new MutationObserver(mutations=>{
        mutations.forEach(mutation=>mutation.addedNodes.forEach(scan));
    }).observe(document.body,{childList:true,subtree:true});
})();