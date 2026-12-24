const MIME = 'text/plain';

export function makeDraggable(element: HTMLElement, key: string): void {
  element.draggable = true;
  element.addEventListener('dragstart', (event) => {
    event.dataTransfer?.setData(MIME, key);
    element.classList.add('dragging');
  });
  element.addEventListener('dragend', () => element.classList.remove('dragging'));
}

export function makeDropTarget(element: HTMLElement, onDrop: (key: string) => void): void {
  element.addEventListener('dragover', (event) => {
    event.preventDefault();
    element.classList.add('drop-target');
  });
  element.addEventListener('dragleave', () => element.classList.remove('drop-target'));
  element.addEventListener('drop', (event) => {
    event.preventDefault();
    element.classList.remove('drop-target');
    const key = event.dataTransfer?.getData(MIME);
    if (key) onDrop(key);
  });
}
