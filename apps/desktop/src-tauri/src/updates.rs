use tauri::{AppHandle, Emitter};
use tauri_plugin_updater::UpdaterExt;

#[derive(serde::Serialize, serde::Deserialize, Clone, Debug, Default, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub struct UpdateInfo {
    pub available: bool,
    pub version: String,
    pub notes: String,
    pub date: String,
}

#[derive(serde::Serialize, serde::Deserialize, Clone, Debug, Default, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub struct UpdateProgress {
    pub state: String,
    pub chunk: Option<usize>,
    pub total: Option<u64>,
}

impl UpdateProgress {
    pub fn downloading(chunk: usize, total: Option<u64>) -> Self {
        Self {
            state: "downloading".to_string(),
            chunk: Some(chunk),
            total,
        }
    }

    pub fn ready() -> Self {
        Self {
            state: "ready".to_string(),
            chunk: None,
            total: None,
        }
    }
}

#[tauri::command]
pub async fn check_update(app: AppHandle) -> Result<UpdateInfo, String> {
    let updater = app.updater().map_err(|err| err.to_string())?;
    let update = updater.check().await.map_err(|err| err.to_string())?;
    match update {
        Some(update) => Ok(UpdateInfo {
            available: true,
            version: update.version.clone(),
            notes: update.body.clone().unwrap_or_default(),
            date: update.date.map(|d| d.to_string()).unwrap_or_default(),
        }),
        None => Ok(UpdateInfo::default()),
    }
}

#[tauri::command]
pub async fn download_and_install(app: AppHandle) -> Result<(), String> {
    let updater = app.updater().map_err(|err| err.to_string())?;
    let update = updater
        .check()
        .await
        .map_err(|err| err.to_string())?
        .ok_or_else(|| "no update available".to_string())?;
    let handle = app.clone();
    update
        .download_and_install(
            move |chunk_length, content_length| {
                let _ = handle.emit(
                    "update-status",
                    UpdateProgress::downloading(chunk_length, content_length),
                );
            },
            || {},
        )
        .await
        .map_err(|err| err.to_string())?;
    let _ = app.emit("update-status", UpdateProgress::ready());
    Ok(())
}

#[tauri::command]
pub fn restart_app(app: AppHandle) {
    app.restart();
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn serializes_update_info_and_progress() {
        assert_eq!(
            serde_json::to_value(UpdateInfo::default()).unwrap(),
            serde_json::json!({
                "available": false,
                "version": "",
                "notes": "",
                "date": ""
            })
        );

        assert_eq!(
            serde_json::to_value(UpdateProgress::downloading(512, Some(2048))).unwrap(),
            serde_json::json!({
                "state": "downloading",
                "chunk": 512,
                "total": 2048
            })
        );

        assert_eq!(
            serde_json::to_value(UpdateProgress::ready()).unwrap(),
            serde_json::json!({
                "state": "ready",
                "chunk": null,
                "total": null
            })
        );
    }
}
