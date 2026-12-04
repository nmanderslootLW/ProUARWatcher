/**
 * Recursive path tree: groups a flat list of rows into nested nodes by a path-segment array per row.
 * Taken from the ProfileUnity Visualizer (frontend/src/app/core/path-tree.ts, same author), reduced to what the
 * Folders tab needs. Windows paths are case-insensitive, so segments that differ only by case share one node; the
 * node shows the spelling seen most often.
 */
export interface PathTreeNode<T> {
  children: Map<string, PathTreeNode<T>>;
  ownItems: T[];
  displaySegment: string;
  /** Vote counting while the tree is built; cleared afterwards. */
  caseVotes?: Map<string, number>;
}

export function buildPathTree<T>(rows: T[], pathOf: (row: T) => string[]): Map<string, PathTreeNode<T>> {
  const root = new Map<string, PathTreeNode<T>>();
  for (const row of rows) {
    const parts = pathOf(row);
    if (parts.length === 0) continue;
    let map = root;
    let node: PathTreeNode<T> | undefined;
    for (const segment of parts) {
      const key = segment.toLowerCase();
      if (!map.has(key)) map.set(key, { children: new Map(), ownItems: [], displaySegment: segment, caseVotes: new Map() });
      node = map.get(key)!;
      node.caseVotes!.set(segment, (node.caseVotes!.get(segment) ?? 0) + 1);
      map = node.children;
    }
    node!.ownItems.push(row);
  }
  finalize(root);
  return root;
}

function finalize<T>(map: Map<string, PathTreeNode<T>>): void {
  for (const node of map.values()) {
    let best = node.displaySegment;
    let count = -1;
    for (const [spelling, n] of node.caseVotes!) {
      if (n > count) {
        best = spelling;
        count = n;
      }
    }
    node.displaySegment = best;
    node.caseVotes = undefined;
    finalize(node.children);
  }
}

/** Every row in `node` and below. */
export function allItems<T>(node: PathTreeNode<T>, out: T[] = []): T[] {
  out.push(...node.ownItems);
  for (const child of node.children.values()) allItems(child, out);
  return out;
}
