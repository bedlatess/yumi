import type { NodeWithStatus } from '../../types/komari';
import { NodeTable } from '../nodes/NodeTable';

interface ListViewProps {
  nodes: NodeWithStatus[];
  onNodeClick: (node: NodeWithStatus) => void;
}

export function ListView({ nodes, onNodeClick }: ListViewProps) {
  return <NodeTable nodes={nodes} onNodeClick={onNodeClick} />;
}