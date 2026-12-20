document.addEventListener("DOMContentLoaded", () => {

    const svg = document.documentElement;
    const ns = "http://www.w3.org/2000/svg";

    // Temporary SVG element for evaluating CSS coordinates
    const probe = document.createElementNS(ns, "rect");

    probe.setAttribute("width", "1");
    probe.setAttribute("height", "1");
    probe.setAttribute("visibility", "hidden");

    svg.appendChild(probe);

    function resolveCoordinate(variable, axis) {
        // Reset coordinates
        probe.style.x = "0px";
        probe.style.y = "0px";

        // Let CSS evaluate var() and calc()
        probe.style.setProperty(axis, `var(${variable})`);

        // Read the resolved SVG coordinate
        const bbox = probe.getBBox();

        return bbox[axis];
    }

    for (const line of svg.querySelectorAll("line.arrow")) {
        for (const attr of ["x1", "y1", "x2", "y2"]) {

            const variable = line.getAttribute("ls-" + attr);
            if (!variable) continue;

            const axis = attr.startsWith("x") ? "x" : "y";
            const value = resolveCoordinate(variable, axis);

            line.setAttribute(attr, value);
        }
    }

    probe.remove();
});