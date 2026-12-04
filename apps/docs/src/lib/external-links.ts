import type { SatteriProcessorOptions } from "@astrojs/markdown-satteri";
import { externalLinkProps } from "@minecraft-servers/ui/external-link";

type HtmlPlugin = NonNullable<SatteriProcessorOptions["hastPlugins"]>[number];

export function externalLinks(siteUrl: string): HtmlPlugin {
  const siteOrigin = new URL(siteUrl).origin;

  return {
    name: "open-external-links",
    element: {
      filter: ["a"],
      visit(node, context) {
        const href = node.properties?.href;
        if (typeof href !== "string") return;

        const url = URL.parse(href, siteUrl);
        if (!url || !["http:", "https:"].includes(url.protocol) || url.origin === siteOrigin)
          return;

        context.setProperty(node, "target", externalLinkProps.target);
        context.setProperty(node, "rel", externalLinkProps.rel.split(" "));
      },
    },
  };
}
