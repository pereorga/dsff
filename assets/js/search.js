/**
 * Concept selector and minor UX search improvements.
 */

import { createAutocomplete, normalizeText } from "./autocomplete.js";
import rawTitles from "./conceptes.json" with { type: "json" };

const conceptes = rawTitles.map((title) => ({
  value: title.trim().toLocaleLowerCase("ca").replace(/\s+/g, "_"),
  title: title.normalize("NFC"),
  search: normalizeText(title),
}));

const conceptInput = document.getElementById("cerca-concepte");
const isMobile = /Android|iPad|iPhone/i.test(navigator.userAgent);

const autocompleteInstance = createAutocomplete({
  inputElement: conceptInput,
  containerElement: conceptInput.closest(".concept-search"),
  data: conceptes,
  onSelect: (entry) => {
    window.location.href = "/concepte/" + encodeURIComponent(entry.value);
  },
  enableTextSelect: isMobile,
});

// Ensure the following is executed with browser back/forward navigation.
window.addEventListener("pageshow", () => {
  // Ensure browser does not try to remember last form value, as it doesn't
  // help.
  const frase = document.getElementById("frase");
  frase.value = new URLSearchParams(location.search).get("frase") || "";

  const hadConcept = conceptInput.value !== "";
  conceptInput.value = "";
  autocompleteInstance.close();

  // If the browser came from searching a concept, focus the concept selector.
  if (hadConcept) {
    if (!isMobile) {
      // Focus the concept search input on desktop only. On mobile, this can
      // cause annoying issues with the keyboard (tested in Chrome on
      // Android).
      conceptInput.focus();
    }

    return;
  }

  // By default, default to focusing the phrase search input.
  if (!isMobile) {
    // On desktop, select the searched value, so it can be replaced by simply
    // typing. This also focuses the input when the field is empty.
    frase.select();
  }
});
