/** The language of the blocks of code that describe a diagram. */
export const DIAGRAM_LANGUAGE = 'mermaid';

/** How much larger than in the chat a diagram may open. */
const ENLARGEMENT = 4;

/**
 * The colours of Mermaid that follow the theme of the application. Those that
 * tell things apart, such as the slices of a pie, stay its own.
 */
const THEME_TOKENS: Record<string, string> = {
  background: '--color-background',
  mainBkg: '--color-surface-raised',
  primaryTextColor: '--color-text-strong',
  nodeBorder: '--color-border-strong',
  nodeTextColor: '--color-text-strong',
  lineColor: '--color-text-muted',
  textColor: '--color-text',
  edgeLabelBackground: '--color-background',
  clusterBkg: '--color-surface',
  clusterBorder: '--color-border',
  signalColor: '--color-text-muted',
  signalTextColor: '--color-text',
  noteBkgColor: '--color-surface',
  noteBorderColor: '--color-warning',
  noteTextColor: '--color-text',
};

/** A diagram drawn as an image, in the size of the chat and larger. */
export interface Diagram {
  image: string;
  enlarged: string;
}

/**
 * Draws a Mermaid diagram in the colours of the application, and fails when
 * its source is wrong. It is an image rather than a part of the page: nothing
 * an agent writes in it can run, load a file or reach the application.
 */
export async function drawDiagram(source: string, dark: boolean): Promise<Diagram> {
  const { default: mermaid } = await import('mermaid');
  const styles = getComputedStyle(document.documentElement);
  const colors = Object.entries(THEME_TOKENS)
    .map(([name, token]) => [name, styles.getPropertyValue(token).trim()])
    .filter(([, color]) => color !== '');
  const { svg, width, height } = await mermaid.render('diagram', source, {
    config: {
      securityLevel: 'strict',
      theme: dark ? 'dark' : 'default',
      themeVariables: { darkMode: dark, ...Object.fromEntries(colors) },
    },
  });
  const background = styles.getPropertyValue('--color-background').trim();
  const sized = (scale: number) => imageOf(svg, width * scale, height * scale, background);
  return { image: sized(1), enlarged: sized(ENLARGEMENT) };
}

/** An image of a drawing that fills its container has a size of its own. */
function imageOf(svg: string, width: number, height: number, background: string): string {
  const root = new DOMParser().parseFromString(svg, 'image/svg+xml').documentElement;
  if (root.localName !== 'svg') {
    throw new Error('the diagram is not a valid image');
  }
  root.setAttribute('width', String(width));
  root.setAttribute('height', String(height));
  const style = (root.getAttribute('style') ?? '').replace(/max-width:[^;]*;?/, '');
  root.setAttribute('style', background ? `background:${background};${style}` : style);
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(new XMLSerializer().serializeToString(root))}`;
}
