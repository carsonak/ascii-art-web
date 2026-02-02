const textInput = document.getElementById("textInput");
const output = document.getElementById("asciiOutput");
const copyBtn = document.getElementById("copyBtn");
const generateBtn = document.getElementById("generateBtn");
const bannerSelect = document.getElementById("bannerSelect");

async function generateASCII() {
    const text = textInput.value;
    const banner = bannerSelect.value;

    if (!text.trim()) {
        output.textContent = "";
        return;
    }

    output.textContent = "Generating...";

    try {
        const res = await fetch("/ascii-art", {
            method: "POST",
            headers: {"Content-Type": "application/x-www-form-urlencoded"},
            body: `text=${encodeURIComponent(text)}&banner=${banner}`
        });

        if (!res.ok) {
            output.textContent = "Error generating ASCII art";
            return;
        }

        const result = await res.text(); 
        output.textContent = result;

    } catch (err) {
        output.textContent = "Server error";
    }
}

generateBtn.addEventListener("click", generateASCII);

copyBtn.addEventListener("click", () => {
    navigator.clipboard.writeText(output.textContent);
    copyBtn.textContent = "Copied!";
    setTimeout(() => copyBtn.textContent = "Copy", 1200);
});
