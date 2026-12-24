/**
 * <wof-tags> is a text field whose values are shown as removable "chips".
 *
 * Values are added by typing them and pressing Enter or comma (or leaving the field), removed
 * with their "×" button or Backspace, and edited by double-clicking them (or pressing Enter
 * when they have focus).
 *
 * Attributes:
 *   label   - The accessible name of the text input.
 *   pattern - A regular expression that values entered by a person must match.
 *
 * Properties:
 *   values  - An array of strings. Assigning it replaces the current values as-is (without
 *             validation or de-duplication) and does not dispatch a "change" event.
 *
 * Events:
 *   change  - Dispatched after a person adds, edits or removes values. The event's "detail"
 *             property is an object with "added" and "removed" arrays.
 *
 * The element does not use a shadow DOM so that page (Bootstrap) styles apply to it.
 */
class WofTags extends HTMLElement {

    #box;
    #input;

    connectedCallback() {
	this.#build();
    }

    get values() {
	return Array.from(this.querySelectorAll(".wof-tag"), (tag) => tag.dataset.value);
    }

    set values(values) {
	this.#build();
	this.querySelectorAll(".wof-tag").forEach((tag) => tag.remove());
	
	for (const value of [].concat(values ?? [])) {
	    this.#input.before(this.#create_tag(String(value)));
	}
    }

    // Children are not created in a constructor because that is not allowed for
    // elements created with document.createElement
    #build() {

	if (this.#box) {
	    return;
	}

	this.#box = document.createElement("div");
	this.#box.className = "form-control wof-tags-box";

	this.#input = document.createElement("input");
	this.#input.type = "text";
	this.#input.className = "wof-tags-input";
	this.#input.dir = "auto";

	if (this.hasAttribute("label")) {
	    this.#input.setAttribute("aria-label", this.getAttribute("label"));
	}

	this.#box.appendChild(this.#input);
	this.appendChild(this.#box);

	// The native "change" events of the inner inputs must not be mistaken for ours
	this.#box.addEventListener("change", (e) => e.stopPropagation());

	this.#box.addEventListener("click", (e) => {
	    if (e.target === this.#box) {
		this.#input.focus();
	    }
	});

	this.#input.addEventListener("keydown", (e) => {

	    if (this.#is_composing(e)) {
		return;
	    }

	    switch (e.key) {
	    case "Enter":
		e.preventDefault();	// Do not submit the parent form
		this.#commit();
		break;
	    case ",":
		e.preventDefault();
		this.#commit();
		break;
	    case "Backspace":
		if (this.#input.value === "") {
		    e.preventDefault();
		    this.#remove(this.#input.previousElementSibling);
		}
		break;
	    }
	});

	// Input methods and virtual keyboards do not always report "," as a key
	this.#input.addEventListener("input", (e) => {

	    this.#set_invalid(this.#input, false);

	    if (!e.isComposing && this.#input.value.includes(",")) {
		this.#commit();
	    }
	});

	this.#input.addEventListener("paste", (e) => {

	    const text = e.clipboardData.getData("text/plain");

	    if (!/[,\r\n]/.test(text)) {
		return;
	    }

	    e.preventDefault();
	    this.#input.setRangeText(text.replace(/[\r\n]+/g, ","), this.#input.selectionStart, this.#input.selectionEnd, "end");
	    this.#commit();
	});

	this.#input.addEventListener("blur", () => {
	    if (this.isConnected) {
		this.#commit();
	    }
	});
    }

    // Safari reports the Enter key that ends a composition with isComposing false
    // and a keyCode of 229
    #is_composing(e) {
	return e.isComposing || e.keyCode === 229;
    }

    #is_valid(value) {
	const pattern = this.getAttribute("pattern");
	return !pattern || new RegExp(pattern, "u").test(value);
    }

    #set_invalid(input, invalid) {
	input.setAttribute("aria-invalid", String(invalid));
	this.#box.classList.toggle("is-invalid", invalid);
    }

    #find(value) {
	const needle = value.toLowerCase();
	return Array.from(this.querySelectorAll(".wof-tag")).find((tag) => tag.dataset.value.toLowerCase() === needle);
    }

    // Turn the (comma-separated) contents of the text input in to values. Anything which
    // fails validation is left in the input so that it can be corrected.
    #commit() {

	const added = [];
	const rejected = [];

	for (const part of this.#input.value.split(",")) {

	    const value = part.trim();

	    if (value === "" || this.#find(value)) {
		continue;
	    }

	    if (!this.#is_valid(value)) {
		rejected.push(value);
		continue;
	    }

	    this.#input.before(this.#create_tag(value));
	    added.push(value);
	}

	this.#input.value = rejected.join(",");
	this.#set_invalid(this.#input, rejected.length > 0);

	if (added.length) {
	    this.#changed(added, []);
	}
    }

    #create_tag(value) {

	const tag = document.createElement("span");
	tag.className = "wof-tag";
	tag.dataset.value = value;

	const text = document.createElement("button");
	text.type = "button";
	text.className = "wof-tag-text";
	text.dir = "auto";
	text.title = "Double-click to edit";
	text.textContent = value;

	const remove = document.createElement("button");
	remove.type = "button";
	remove.className = "wof-tag-remove";
	remove.setAttribute("aria-label", "Remove " + value);
	remove.textContent = "×";

	text.addEventListener("dblclick", () => this.#edit(tag));

	// A click with no click count comes from the keyboard
	text.addEventListener("click", (e) => {
	    if (e.detail === 0) {
		this.#edit(tag);
	    }
	});

	remove.addEventListener("click", () => {
	    this.#input.focus();
	    this.#remove(tag);
	});

	tag.append(text, remove);
	return tag;
    }

    #remove(tag) {

	if (!tag) {
	    return;
	}

	tag.remove();
	this.#changed([], [tag.dataset.value]);
    }

    #edit(tag) {

	const old_value = tag.dataset.value;

	const editor = document.createElement("input");
	editor.type = "text";
	editor.className = "wof-tag-editor";
	editor.dir = "auto";
	editor.value = old_value;
	editor.size = Math.max(old_value.length, 3);
	editor.setAttribute("aria-label", "Edit " + old_value);

	const children = Array.from(tag.childNodes);
	tag.replaceChildren(editor);

	let done = false;

	const finish = (save) => {

	    if (done) {
		return;
	    }

	    done = true;

	    const value = editor.value.trim();
	    const other = this.#find(value);

	    this.#set_invalid(editor, false);
	    tag.replaceChildren(...children);

	    if (!save || value === old_value || (other && other !== tag) || (value && !this.#is_valid(value))) {
		return;
	    }

	    if (value === "") {
		this.#remove(tag);
		return;
	    }

	    tag.replaceWith(this.#create_tag(value));
	    this.#changed([value], [old_value]);
	};

	editor.addEventListener("keydown", (e) => {

	    if (this.#is_composing(e)) {
		return;
	    }

	    if (e.key === "Enter" || e.key === "Escape") {
		e.preventDefault();
		finish(e.key === "Enter");
		this.#input.focus();
	    }
	});

	editor.addEventListener("input", () => {
	    const value = editor.value.trim();
	    this.#set_invalid(editor, value !== "" && !this.#is_valid(value));
	});

	editor.addEventListener("blur", () => finish(true));

	editor.focus();
	editor.select();
    }

    #changed(added, removed) {
	this.dispatchEvent(new CustomEvent("change", {
	    bubbles: true,
	    detail: { added: added, removed: removed },
	}));
    }
}

customElements.define("wof-tags", WofTags);
