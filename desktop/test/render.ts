import { createElement, type ComponentType } from "react";
import { act, fireEvent as fire, render as renderElement } from "@testing-library/react";

export { act, cleanup, screen, waitFor, within } from "@testing-library/react";

/** render renders a view with its props; rerender gives it others. */
export function render<P extends object>(view: ComponentType<P>, props: P) {
  const result = renderElement(createElement(view, props));
  return { ...result, rerender: (next: P) => result.rerender(createElement(view, next)) };
}

/** fires runs an event and waits for what its handler does at once, such as a call that is mocked. */
const fires =
  <A extends unknown[]>(event: (...args: A) => boolean) =>
  (...args: A) =>
    act(async () => {
      event(...args);
      await new Promise((resolve) => setTimeout(resolve));
    });

export const fireEvent = Object.assign(fires(fire), { click: fires(fire.click), input: fires(fire.input), keyDown: fires(fire.keyDown) });
