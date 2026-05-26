import "@testing-library/jest-dom/vitest";

// jsdom 不实现 ResizeObserver — cmdk Dialog / Radix 组件依赖；空 stub 足够测试通过
if (typeof globalThis.ResizeObserver === "undefined") {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof globalThis.ResizeObserver;
}

// jsdom 不实现 Element.prototype.scrollIntoView — cmdk 自动滚动选中项要用
if (typeof Element !== "undefined" && !Element.prototype.scrollIntoView) {
  Element.prototype.scrollIntoView = function () {};
}
