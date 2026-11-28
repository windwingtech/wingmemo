import { DiaryService } from "../bindings/changeme";
import { WindowManager } from "../bindings/changeme";

import { Events } from '@wailsio/runtime';
window.WailsEvents = Events;

(async () => {
  try {
    window.GoDiary = {
      // 数据服务
      listDir: DiaryService.ListDir,
      readDiary: DiaryService.ReadDiary,
      saveDiary: DiaryService.SaveDiary,
      createDiary: DiaryService.CreateDiary,
      deleteDiary: DiaryService.DeleteDiary,
      search: DiaryService.Search,
      getDataRoot: DiaryService.GetDataRoot,
      getI18n: DiaryService.GetI18n,
      saveImage: DiaryService.SaveImage,          // 保留，签名变为 (relDiaryPath, base64)
      exportMd: DiaryService.ExportMarkdown,      // 保留，传单个 Diary
      openSettingFile: DiaryService.OpenSettingFile,
      createDir: DiaryService.CreateDir,
      renameDiary: DiaryService.RenameDiary,
      deleteDir: DiaryService.DeleteDir,
      moveDiary: DiaryService.MoveDiary,
      moveDir: DiaryService.MoveDir,
      cleanupBlockImages: DiaryService.CleanupBlockImages,
      cleanupAllImages: DiaryService.CleanupAllImages,
      openDiaryWindow: WindowManager.OpenDiaryWindow,
      showListWindow: WindowManager.ShowListWindow,
      updateDiaryWindowPath: WindowManager.UpdateDiaryWindowPath,
      logFromFrontend: DiaryService.LogFromFrontend,
      openExternalFile: DiaryService.OpenExternalFile,
      getStartupInfoAndPending: DiaryService.GetStartupInfoAndPending,
      getCompactMode: DiaryService.GetCompactMode,
      setCompactMode: DiaryService.SetCompactMode,
    };

    // 在触发 wails-ready 之前先加载翻译表，保证 initApp 及后续 t() 调用能取到本地化文本
    try {
      const res = await window.GoDiary.getI18n();
      // Wails v3 多返回值会转换为数组 [locale, messages]，兼容对象形式
      const locale = Array.isArray(res) ? res[0] : (res.locale || res.Locale || 'zh-CN');
      const messages = Array.isArray(res) ? res[1] : (res.messages || res.Messages || {});
      window.I18N = { locale: locale, messages: messages || {} };
      if (window.applyI18n) window.applyI18n();
      if (window.I18N.locale) document.documentElement.lang = window.I18N.locale;
    } catch (i18nErr) {
      console.error(t('fe.log.i18n_load_failed'), i18nErr);
      window.I18N = { locale: 'zh-CN', messages: {} };
    }

    console.log(t('fe.log.api_mounted'));
    window.dispatchEvent(new Event('wails-ready'));
  } catch (e) {
    // 把错误信息直接写到页面上，用户能看到
    document.body.innerHTML = '<h1 style="color:red;padding:20px;">' + (window.t ? window.t('fe.init_failed') : 'Frontend init failed') + '</h1><pre>' + e.message + '\n' + e.stack + '</pre>';
  }
})();