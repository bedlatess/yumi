import type { NodeWithStatus } from '../../types/komari';
import { NodeCard } from '../nodes/NodeCard';

interface CardsViewProps {
  nodes: NodeWithStatus[];
  enableGroups?: boolean;
  onNodeClick: (node: NodeWithStatus) => void;
}

export function CardsView({ nodes, enableGroups, onNodeClick }: CardsViewProps) {
  if (nodes.length === 0) return null;

  if (!enableGroups) {
    return (
      <div className="w-full grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-6">
        {nodes.map((node) => (
          <NodeCard key={node.uuid} node={node} onClick={onNodeClick} />
        ))}
      </div>
    );
  }

  const groups = new Map<string, NodeWithStatus[]>();
  const ungrouped: NodeWithStatus[] = [];
  for (const node of nodes) {
    if (node.group) {
      const list = groups.get(node.group);
      if (list) list.push(node);
      else groups.set(node.group, [node]);
    } else {
      ungrouped.push(node);
    }
  }

  return (
    <>
      {Array.from(groups.entries()).map(([name, groupNodes]) => (
        <div key={name} className="mb-8">
          <div className="flex items-center gap-3 mb-3 pl-1">
            <div className="w-1 h-5 rounded-full bg-accent/50" />
            <span className="text-sm font-mono font-semibold text-text-primary uppercase tracking-wider">{name}</span>
            <span className="text-[11px] text-text-tertiary font-mono px-2 py-0.5 rounded-full bg-white/[0.04] border border-white/[0.06]">{groupNodes.length}</span>
          </div>
          <div className="w-full grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-6">
            {groupNodes.map((node) => (
              <NodeCard key={node.uuid} node={node} onClick={onNodeClick} />
            ))}
          </div>
        </div>
      ))}
      {ungrouped.length > 0 && (
        <div className="w-full grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-6 mt-6">
          {ungrouped.map((node) => (
            <NodeCard key={node.uuid} node={node} onClick={onNodeClick} />
          ))}
        </div>
      )}
    </>
  );
}