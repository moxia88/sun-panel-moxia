import { ss } from '@/utils/storage'
import { PanelPanelConfigStyleEnum, PanelStateNetworkModeEnum } from '@/enums'
import defaultBackground from '@/assets/defaultBackground.webp'
const LOCAL_NAME = 'panelStorage'

const defaultFooterHtml = ''

// Older configs saved the upstream "Powered By" footer; drop it so the
// link does not come back after upgrading. Custom footers are untouched.
export function sanitizeFooterHtml(html?: string): string {
  if (html && html.includes('Powered By') && html.includes('github.com/hslr-s/sun-panel'))
    return ''
  return html || ''
}

export function defaultStatePanelConfig(): Panel.panelConfig {
  return {
    backgroundImageSrc: defaultBackground,
    backgroundBlur: 0,
    backgroundMaskNumber: 0,
    iconStyle: PanelPanelConfigStyleEnum.icon,
    iconTextColor: '#ffffff',
    iconBackgroundOpacity: 42,
    iconBackgroundColor: '#2a2a2a',
    iconShape: 'original',
    frequentGroupShow: true,
    iconRadius: 22,
    iconTextInfoHideDescription: false,
    iconTextIconHideTitle: false,
    logoText: 'Sun-Panel',
    logoImageSrc: '',
    clockShowSecond: false,
    searchBoxShow: false,
    searchBoxSearchIcon: false,
    marginBottom: 10,
    marginTop: 10,
    maxWidth: 1200,
    maxWidthUnit: 'px',
    marginX: 5,
    footerHtml: defaultFooterHtml,
    systemMonitorShow: false,
    systemMonitorShowTitle: true,
    systemMonitorPublicVisitModeShow: false,
    netModeChangeButtonShow: true,

  }
}

export function defaultState(): Panel.State {
  return {
    rightSiderCollapsed: false,
    leftSiderCollapsed: false,
    networkMode: PanelStateNetworkModeEnum.wan,
    panelConfig: { ...defaultStatePanelConfig() },
  }
}

export function getLocalState(): Panel.State {
  const localState = ss.get(LOCAL_NAME)
  const state = { ...defaultState(), ...localState }
  state.panelConfig = { ...defaultStatePanelConfig(), ...state.panelConfig }
  state.panelConfig.footerHtml = sanitizeFooterHtml(state.panelConfig.footerHtml)
  return state
}

export function setLocalState(state: Panel.State) {
  ss.set(LOCAL_NAME, state)
}

export function removeLocalState() {
  ss.remove(LOCAL_NAME)
}
