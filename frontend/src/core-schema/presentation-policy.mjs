// Only hide controls in protocol editors. Never strip stored data or the core schema.
// DNS/routing configuration has its own pages. System socket marking and
// namespaces are intentionally left to advanced/manual configuration.
export const hiddenProtocolFields = new Set([
  'domain_resolver', 'stun_domain_resolver', 'routing_mark', 'netns',
])
