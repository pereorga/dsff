const collator = new Intl.Collator("ca");

function canonicalText(text) {
  return text.normalize("NFC").toLocaleLowerCase("ca").replaceAll("’", "'");
}

export function normalizeText(text) {
  // Fold Catalan vowels but keep ç distinct from c.
  return canonicalText(text)
    .replace(/à/g, "a")
    .replace(/[èé]/g, "e")
    .replace(/[íï]/g, "i")
    .replace(/[òó]/g, "o")
    .replace(/[úü]/g, "u");
}

function rank(title, query) {
  if (title === query) return 0;
  if (title.startsWith(query)) return 1;
  if (title.split(/[\s-]+/).some((word) => word.startsWith(query))) return 2;
  return 3;
}

export function rankMatches(items, term, normalized) {
  const accented = canonicalText(term);
  return items
    .map((item) => ({
      item,
      rank: rank(item.search, normalized),
      exactAccent:
        accented !== normalized && canonicalText(item.title).includes(accented)
          ? 0
          : 1,
    }))
    .sort(
      (a, b) =>
        a.rank - b.rank ||
        a.exactAccent - b.exactAccent ||
        collator.compare(a.item.title, b.item.title),
    )
    .map(({ item }) => item);
}

function formatTitle(text) {
  return text
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replace(/\d/g, "<sup>$&</sup>");
}

// Catalan accent folding preserves the offsets of the NFC title.
export function highlightMatches({ title, search }, query) {
  if (!query || title.length !== search.length) return formatTitle(title);

  let html = "";
  let from = 0;
  let start = search.indexOf(query);
  while (start !== -1) {
    html += formatTitle(title.slice(from, start));
    from = start + query.length;
    while (search.startsWith(query, from)) from += query.length;
    html += `<span class="highlight">${formatTitle(title.slice(start, from))}</span>`;
    start = search.indexOf(query, from);
  }
  return html + formatTitle(title.slice(from));
}

export function createAutocomplete({
  inputElement,
  containerElement,
  data,
  onSelect,
  enableTextSelect,
}) {
  const listboxId = `${inputElement.id}-listbox`;
  inputElement.setAttribute("role", "combobox");
  inputElement.setAttribute("aria-autocomplete", "list");
  inputElement.setAttribute("aria-expanded", "false");
  inputElement.setAttribute("aria-controls", listboxId);

  const status = document.createElement("div");
  status.setAttribute("role", "status");
  status.className = "autocomplete-status";
  containerElement.appendChild(status);

  const autocompleteContainer = document.createElement("div");
  autocompleteContainer.id = listboxId;
  autocompleteContainer.setAttribute("role", "listbox");
  autocompleteContainer.setAttribute("aria-label", "Conceptes");
  autocompleteContainer.className = "autocomplete-container";
  autocompleteContainer.tabIndex = -1;
  containerElement.appendChild(autocompleteContainer);

  const items = autocompleteContainer.children;
  let selectedIndex = 0;

  // Track whether mouse has moved (to prevent hover selection on stationary mouse).
  let mouseHasMoved = true;

  // Track if we should select all text on focus (for mobile UX).
  let shouldSelectOnFocus = true;

  function closeAutocomplete() {
    autocompleteContainer.innerHTML = "";
    autocompleteContainer.classList.remove("active");
    status.textContent = "";
    inputElement.setAttribute("aria-expanded", "false");
    inputElement.removeAttribute("aria-activedescendant");
  }

  function selectItem(index) {
    selectedIndex = index;
    for (let i = 0; i < items.length; i++) {
      const item = items[i];
      if (i === index) {
        item.classList.add("selected");
        item.setAttribute("aria-selected", "true");
        inputElement.setAttribute("aria-activedescendant", item.id);
        item.scrollIntoView({ behavior: "instant", block: "nearest" });
      } else {
        item.classList.remove("selected");
        item.setAttribute("aria-selected", "false");
      }
    }
  }

  function displayAutocomplete(matches, query) {
    if (matches.length === 0) {
      closeAutocomplete();
      status.textContent = "No s'ha trobat cap concepte.";
      return;
    }

    autocompleteContainer.innerHTML = "";
    status.textContent = "";
    autocompleteContainer.classList.add("active");
    inputElement.setAttribute("aria-expanded", "true");

    for (const [index, entry] of matches.entries()) {
      const item = document.createElement("div");
      item.id = `${listboxId}-option-${index}`;
      item.setAttribute("role", "option");
      item.className = "autocomplete-item";
      item.innerHTML = highlightMatches(entry, query);

      item.addEventListener("click", () => {
        closeAutocomplete();
        onSelect(entry);
      });

      // Sync mouse hover with keyboard selection.
      item.addEventListener("mouseenter", () => {
        if (mouseHasMoved) {
          selectItem(index);
        }
      });

      autocompleteContainer.appendChild(item);
    }
    selectItem(0);
  }

  autocompleteContainer.addEventListener("mousemove", () => {
    mouseHasMoved = true;
  });

  // Select text when focusing the input (for easy replacement, especially on mobile).
  if (enableTextSelect) {
    inputElement.addEventListener("focus", () => {
      if (shouldSelectOnFocus && inputElement.value) {
        setTimeout(() => inputElement.select(), 0);
      }
    });

    inputElement.addEventListener("blur", () => {
      shouldSelectOnFocus = true;
    });
  }

  inputElement.addEventListener("input", (e) => {
    shouldSelectOnFocus = false;
    const searchTerm = e.target.value.trim();
    const searchTermNormalized = normalizeText(searchTerm).replace(
      /\s+(?=\d+$)/,
      "",
    );

    // Reset mouse tracking when results change.
    mouseHasMoved = false;

    if (searchTerm.length === 0) {
      closeAutocomplete();
      return;
    }

    const candidates = data.filter((entry) =>
      entry.search.includes(searchTermNormalized),
    );
    const matches = rankMatches(candidates, searchTerm, searchTermNormalized);
    // Keep every exact match even when there are more than ten.
    let limit = 10;
    while (matches[limit]?.search === searchTermNormalized) limit++;
    displayAutocomplete(matches.slice(0, limit), searchTermNormalized);
  });

  inputElement.addEventListener("keydown", (e) => {
    mouseHasMoved = false;

    if (e.isComposing) return;
    if (e.key === "Escape" || e.key === "Tab") {
      if (e.key === "Escape" && (items.length || status.textContent))
        e.preventDefault();
      closeAutocomplete();
      return;
    }
    if (items.length === 0) {
      return;
    }

    if (e.key === "ArrowDown") {
      e.preventDefault();
      selectItem((selectedIndex + 1) % items.length);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      selectItem((selectedIndex + items.length - 1) % items.length);
    } else if (e.key === "Enter") {
      e.preventDefault();
      items[selectedIndex].click();
    }
  });

  document.addEventListener("click", (e) => {
    if (!containerElement.contains(e.target)) {
      closeAutocomplete();
    }
  });

  return { close: closeAutocomplete };
}
