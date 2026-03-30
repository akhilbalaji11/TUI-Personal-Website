const tabButtons = Array.from(document.querySelectorAll("[data-tab-button]"));
const panels = Array.from(document.querySelectorAll("[data-panel]"));
const commandOutput = document.querySelector("[data-command-output]");
const prefersReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

let activeIndex = Math.max(
  0,
  tabButtons.findIndex((button) => button.classList.contains("is-active")),
);

function activateTab(index, options = {}) {
  const normalizedIndex = (index + tabButtons.length) % tabButtons.length;
  activeIndex = normalizedIndex;

  tabButtons.forEach((button, buttonIndex) => {
    const isActive = buttonIndex === normalizedIndex;
    button.classList.toggle("is-active", isActive);
    button.setAttribute("aria-selected", String(isActive));
    button.tabIndex = isActive ? 0 : -1;
  });

  panels.forEach((panel, panelIndex) => {
    const isActive = panelIndex === normalizedIndex;
    panel.hidden = !isActive;
    panel.classList.toggle("is-active", isActive);
  });

  if (commandOutput) {
    commandOutput.textContent = tabButtons[normalizedIndex].dataset.command || "open section";
  }

  if (options.focus) {
    tabButtons[normalizedIndex].focus();
  }
}

function scrollActivePanel(amount) {
  const shell = panels[activeIndex]?.querySelector(".panel-shell");
  if (!shell) {
    return;
  }

  shell.scrollBy({
    top: amount,
    behavior: prefersReducedMotion ? "auto" : "smooth",
  });
}

tabButtons.forEach((button, index) => {
  button.addEventListener("click", () => activateTab(index, { focus: true }));
});

document.addEventListener("keydown", (event) => {
  if (event.metaKey || event.ctrlKey || event.altKey) {
    return;
  }

  const target = event.target;
  if (target instanceof HTMLElement && /input|textarea|select/i.test(target.tagName)) {
    return;
  }

  switch (event.key) {
    case "ArrowRight":
    case "l":
      event.preventDefault();
      activateTab(activeIndex + 1, { focus: true });
      break;
    case "ArrowLeft":
    case "h":
      event.preventDefault();
      activateTab(activeIndex - 1, { focus: true });
      break;
    case "ArrowDown":
    case "j":
      event.preventDefault();
      scrollActivePanel(96);
      break;
    case "ArrowUp":
    case "k":
      event.preventDefault();
      scrollActivePanel(-96);
      break;
    case "1":
    case "2":
    case "3":
      event.preventDefault();
      activateTab(Number(event.key) - 1, { focus: true });
      break;
    case "Home": {
      const shell = panels[activeIndex]?.querySelector(".panel-shell");
      if (!shell) {
        return;
      }
      event.preventDefault();
      shell.scrollTo({ top: 0, behavior: prefersReducedMotion ? "auto" : "smooth" });
      break;
    }
    case "End": {
      const shell = panels[activeIndex]?.querySelector(".panel-shell");
      if (!shell) {
        return;
      }
      event.preventDefault();
      shell.scrollTo({
        top: shell.scrollHeight,
        behavior: prefersReducedMotion ? "auto" : "smooth",
      });
      break;
    }
  }
});

function seedStarfield() {
  const starfield = document.querySelector("[data-starfield]");
  if (!starfield) {
    return;
  }

  const glyphs = ["✦", "◇", "✧", "·", "+"];
  for (let index = 0; index < 18; index += 1) {
    const star = document.createElement("span");
    star.className = "star";
    star.textContent = glyphs[index % glyphs.length];
    star.style.left = `${6 + Math.random() * 88}%`;
    star.style.top = `${8 + Math.random() * 78}%`;
    star.style.animationDelay = `${Math.random() * 4}s`;
    star.style.animationDuration = `${3 + Math.random() * 3.4}s`;
    star.style.fontSize = `${0.72 + Math.random() * 0.45}rem`;
    starfield.appendChild(star);
  }
}

seedStarfield();
activateTab(activeIndex);
