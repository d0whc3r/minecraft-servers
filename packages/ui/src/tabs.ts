export function handleTabKey(event: KeyboardEvent) {
  const tab = event.target instanceof Element ? event.target.closest('[role="tab"]') : null;
  const list = tab?.closest('[role="tablist"]');
  if (!list) return;

  const tabs = Array.from(list.querySelectorAll<HTMLButtonElement>('button[role="tab"]'));
  const current = tabs.findIndex((candidate) => candidate === tab);
  const last = tabs.length - 1;
  let next: number;
  switch (event.key) {
    case "ArrowLeft":
      next = current === 0 ? last : current - 1;
      break;
    case "ArrowRight":
      next = current === last ? 0 : current + 1;
      break;
    case "Home":
      next = 0;
      break;
    case "End":
      next = last;
      break;
    default:
      return;
  }
  const target = tabs[next];
  if (!target) return;
  event.preventDefault();
  target.focus();
  target.click();
}
