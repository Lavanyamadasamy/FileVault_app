import { useRef, useEffect, useState } from 'react';
import {
    Box,
    Typography,
    Chip,
    List,
    ListItem,
    LinearProgress,
    Button,
    Dialog,
    DialogTitle,
    DialogContent,
    DialogActions,
} from '@mui/material';
import CheckCircleIcon from '@mui/icons-material/CheckCircle';
import ErrorIcon from '@mui/icons-material/Error';
import CloudUploadIcon from '@mui/icons-material/CloudUpload';
import '../styles/upload.scss';
import { useOutletContext } from 'react-router-dom';
import ReplayIcon from '@mui/icons-material/Replay';
import React from 'react';


interface UploadFile {
    name: string;
    uuid: string;
    file_name?: string;
    size: number;
    status: 'uploading' | 'done' | 'error' | 'ExtractionSkipped' | 'processing' | 'uploaded';
    progress: number;
    rawFile: File;
    hasChunkError?: boolean;
    showProgressBar?: boolean;
}


type UploadContextType = {
    files: UploadFile[];
    setFiles: React.Dispatch<React.SetStateAction<UploadFile[]>>;
};
type UploadStatus = UploadFile['status'];

type FileProgressUpdate = {
    uuid: string;
    status: UploadStatus;
    percent: number;
};

const Upload = () => {
    const { files, setFiles } = useOutletContext<UploadContextType>();
    const fileInputRef = useRef<HTMLInputElement>(null);
    const [duplicateQueue, setDuplicateQueue] = useState<UploadFile[]>([]);
    const [pendingFiles, setPendingFiles] = useState<UploadFile[]>([]);
    const currentDuplicate = duplicateQueue.length > 0 ? duplicateQueue[0] : null;
    const uploadedNamesRef = useRef<Set<string>>(new Set());
    const failedFiles = new Set<string>();
    const API_URL = import.meta.env.VITE_API_URL;

    const pendingUpdates = useRef<FileProgressUpdate[]>([]);
    //checks every 500ms for any new progress updates and reflects them in the React state
    useEffect(() => {
        const interval = setInterval(() => {
            if (pendingUpdates.current.length > 0) {
                const updates = [...pendingUpdates.current];
                pendingUpdates.current.length = 0;

                setFiles((prev) => {
                    const updated = [...prev];
                    updates.forEach(({ uuid, status, percent }) => {
                        const idx = updated.findIndex((f) => f.uuid === uuid);
                        if (idx !== -1) {
                            updated[idx] = {
                                ...updated[idx],
                                status,
                                progress: percent,
                                showProgressBar: !['done', 'uploaded', 'ExtractionSkipped'].includes(status),
                            };
                        }
                        updateFileStatus(uuid, status, percent);
                    });
                    return updated;
                });
            }
        }, 500);

        return () => clearInterval(interval);
    }, []);


    const normalizeFilename = (name: string): string =>
        name.trim().replace(/\s+/g, ' ').replace(/\s*\.\s*/g, '.').toLowerCase();

    const updateFileStatus = (
        uuid: string,
        incomingStatus: UploadFile['status'],
        incomingProgress?: number,
        hasChunkError = false,
        force = false
    ) => {
        setFiles((prev) =>
            prev.map((f) => {
                if (f.uuid !== uuid) return f;

                // Prevent overwriting error unless forced
                if (!force && f.status === 'error' && f.hasChunkError) {
                    console.log(`Ignoring status update for errored file ${f.name}`);
                    return f;
                }

                return {
                    ...f,
                    status: incomingStatus,
                    progress: incomingProgress ?? f.progress,
                    hasChunkError: hasChunkError || f.hasChunkError,
                    showProgressBar: !(incomingProgress === 100 && ['done', 'uploaded', 'ExtractionSkipped'].includes(incomingStatus)),
                };
            })
        );
    };

    const fetchWithTimeout = (url: string, options: RequestInit, timeout = 1500): Promise<Response> => {
        return new Promise((resolve, reject) => {
            const timer = setTimeout(() => reject(new Error("Fetch timeout")), timeout);
            fetch(url, options)
                .then((res) => {
                    clearTimeout(timer);
                    resolve(res);
                })
                .catch((err) => {
                    clearTimeout(timer);
                    reject(err);
                });
        });
    };

    const uploadFiles = async (files: UploadFile[], mode?: 'replace' | 'keepBoth' | 'skip') => {
        const token = localStorage.getItem('authToken') || '';
        const chunkSize = 5 * 1024 * 1024;
        for (const file of files) {
            try {
                const { rawFile, uuid } = file;
                const fileId = crypto.randomUUID();
                const totalChunks = Math.ceil(rawFile.size / chunkSize);
                const originalName = normalizeFilename(rawFile.name);

                pendingUpdates.current.push({ uuid, status: 'uploading', percent: 0 });

                for (let index = 0; index < totalChunks; index++) {
                    const chunk = rawFile.slice(index * chunkSize, (index + 1) * chunkSize);
                    const formData = new FormData();
                    formData.append('chunk', chunk);
                    formData.append('fileId', fileId);
                    formData.append('index', index.toString());

                    if (!navigator.onLine) {
                        throw new Error("Offline before fetch");
                    }

                    try {
                        const res = await fetchWithTimeout(`${API_URL}/api/upload-chunk`, {
                            method: 'POST',
                            headers: { Authorization: `Bearer ${token}` },
                            body: formData,
                        });

                        if (!res.ok) throw new Error(`Chunk ${index} failed`);

                        const uploadedBytes = Math.min((index + 1) * chunkSize, rawFile.size);

                        if (!failedFiles.has(uuid)) {
                            const percent = Math.round((uploadedBytes / rawFile.size) * 100);
                            updateFileStatus(uuid, 'uploading', percent); 
                            pendingUpdates.current.push({ uuid, status: 'uploading', percent });
                        }

                    } catch (err) {
                        console.error(`Chunk ${index} failed:`, err);
                        pendingUpdates.current = pendingUpdates.current.filter(u => u.uuid !== uuid);
                        failedFiles.add(uuid);
                        updateFileStatus(uuid, 'error', 0, true);
                        throw err;
                    }
                }

                const bodyPayload: any = {
                    fileId,
                    originalFileName: originalName,
                    ...(mode && { mode }),
                };

                const stitchRes = await fetch(`${API_URL}/api/stitch-file`, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                        Authorization: `Bearer ${token}`,
                    },
                    body: JSON.stringify(bodyPayload),
                });

                const stitchResult = await stitchRes.json();
                console.log(`Stitch result for ${originalName}:`, stitchResult);

                if (!failedFiles.has(uuid)) {
                    pendingUpdates.current = pendingUpdates.current.filter(u => u.uuid !== uuid);
                    updateFileStatus(uuid, 'uploaded', 100);
                }

                setFiles((prev) => {
                    const normalized = normalizeFilename(rawFile.name);
                    const alreadyExists = prev.some(f => normalizeFilename(f.name) === normalized);
                    return alreadyExists ? prev : [...prev, file];
                });

                uploadedNamesRef.current.add(normalizeFilename(rawFile.name));
            } catch (err) {
                console.error(`Upload failed for ${file.name}:`, err);
                failedFiles.add(file.uuid);
                updateFileStatus(file.uuid, 'error', 0, true);
            }
        }

        if (pendingUpdates.current.length > 0) {
            const updates = [...pendingUpdates.current];
            pendingUpdates.current.length = 0;

            updates.forEach(({ uuid, status, percent }) => {
                if (!failedFiles.has(uuid)) {
                    updateFileStatus(uuid, status, percent);
                }
            });
        }
    };

    const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        const selectedFiles = e.target.files;
        if (!selectedFiles || selectedFiles.length === 0) return;

        const incomingFiles = Array.from(selectedFiles);

        const existingNames = new Set(files.map(f => normalizeFilename(f.name)));
        const duplicates: UploadFile[] = [];
        const uniques: UploadFile[] = [];

        for (const file of incomingFiles) {
            const normalized = normalizeFilename(file.name);
            const uploadFile: UploadFile = {
                name: normalized,
                rawFile: file,
                size: file.size,
                uuid: crypto.randomUUID(),
                status: 'uploading',
                progress: 0,
            };

            if (existingNames.has(normalized)) {
                duplicates.push(uploadFile);
            } else {
                uniques.push(uploadFile);
            }
        }

        if (duplicates.length > 0) {
            setDuplicateQueue(duplicates);
            setPendingFiles(uniques);
        } else {
            setFiles((prev) => [...prev, ...uniques]);
            uploadFiles(uniques);
        }

        e.target.value = '';
    };

    useEffect(() => {
        const normalizedSet = new Set(files.map(f => normalizeFilename(f.name)));
        uploadedNamesRef.current = normalizedSet;
    }, [files]);

    const handleDrop = (e: React.DragEvent<HTMLDivElement>) => {
        e.preventDefault();
        const droppedFiles = e.dataTransfer.files;
        if (!droppedFiles || droppedFiles.length === 0) return;

        const incomingFiles = Array.from(droppedFiles);
        console.log("Dropped raw files:", incomingFiles.map(f => f.name));

        setFiles((prevFiles) => {
            const existingNames = uploadedNamesRef.current;

            const duplicates: UploadFile[] = [];
            const uniques: UploadFile[] = [];

            for (const file of incomingFiles) {
                const normalized = normalizeFilename(file.name);
                const uploadFile: UploadFile = {
                    name: normalized,
                    rawFile: file,
                    size: file.size,
                    uuid: crypto.randomUUID(),
                    status: 'uploading',
                    progress: 0,
                };

                if (existingNames.has(normalized)) {
                    duplicates.push(uploadFile);
                } else {
                    uniques.push(uploadFile);
                }
            }


            if (duplicates.length > 0) {
                setDuplicateQueue(duplicates);
                setPendingFiles(uniques);
                return prevFiles;
            } else {
                uploadFiles(uniques);
                return [...prevFiles, ...uniques];
            }
        });
    };

    const handleRetry = async (file: UploadFile) => {
        failedFiles.delete(file.uuid); // Allow status updates again
        updateFileStatus(file.uuid, 'uploading', 0); // reset UI
        await uploadFiles([file]); // Re-attempt full upload
    };

    const handleCancel = (filename: string) => {
        const normalized = normalizeFilename(filename);
        setFiles((prev) => prev.filter((f) => normalizeFilename(f.name) !== normalized));
    };

    useEffect(() => {
        const eventSource = new EventSource(`${API_URL}/api/events`);

        eventSource.onmessage = (event) => {
            const message = event.data;
            console.log("SSE message ===>", message);
        };

        eventSource.onerror = () => {
            console.warn("SSE disconnected");
            eventSource.close();
        };

        return () => {
            eventSource.close();
        };
    }, []);

    const handleReplace = () => {
        if (!currentDuplicate) return;
        setFiles((prev) =>
            prev.map((f) =>
                normalizeFilename(f.name) === normalizeFilename(currentDuplicate.name)
                    ? currentDuplicate
                    : f
            )
        );

        // Update deduplication map
        uploadedNamesRef.current.add(normalizeFilename(currentDuplicate.name));

        // Trigger backend overwrite
        uploadFiles([currentDuplicate], 'replace');

        // Flush modal queue
        setDuplicateQueue((q) => q.slice(1));
    };

    const handleKeepBoth = () => {
        if (!currentDuplicate) return;

        const timestamp = new Date().toISOString().replace(/[:.]/g, '-');
        const renamed: UploadFile = {
            ...currentDuplicate,
            name: `${currentDuplicate.name} (${timestamp})`,
            uuid: crypto.randomUUID(),
        };

        setFiles((prev) => [...prev, renamed]);
        uploadedNamesRef.current.add(normalizeFilename(renamed.name));
        uploadFiles([renamed], 'keepBoth');
        setDuplicateQueue((q) => q.slice(1));
    };

    const handleSkip = () => {
        setDuplicateQueue((q) => q.slice(1));
    };

    useEffect(() => {
        const hasActiveUploads = files.some(f => f.status === 'uploading');

        const handleBeforeUnload = (e: BeforeUnloadEvent) => {
            if (hasActiveUploads) {
                e.preventDefault();
                e.returnValue = ''; // Required for Chrome
            }
        };

        window.addEventListener('beforeunload', handleBeforeUnload);

        return () => {
            window.removeEventListener('beforeunload', handleBeforeUnload);
        };
    }, [files]);


    useEffect(() => {
        if (duplicateQueue.length === 0 && pendingFiles.length > 0) {
            setFiles((prev) => [...prev, ...pendingFiles]);
            uploadFiles(pendingFiles);
            setPendingFiles([]);
        }
    }, [duplicateQueue, pendingFiles]);

    const FileRow = React.memo(({ file, handleRetry, handleCancel }: {
        file: UploadFile;
        handleRetry: (file: UploadFile) => void;
        handleCancel: (fileName: string) => void;
    }) => (
        <ListItem key={file.uuid} divider sx={{ flexDirection: 'column', alignItems: 'flex-start' }}>
            <Typography variant="subtitle1" fontWeight={600}>{file.name}</Typography>
            <Box display="flex" justifyContent="space-between" width="100%" mt={1}>
                <Typography variant="body2" color="textSecondary">
                    {(file.size / 1024 / 1024).toFixed(2)} MB
                </Typography>
                {/* Show "Processing" during chunk upload */}
                {file.status === 'uploading' && (
                    <Chip label="Processing" color="warning" icon={<CloudUploadIcon />} />
                )}

                {/* Show "Done" after stitching completes */}
                {file.status === 'uploaded' && (
                    <Chip label="Done" color="success" icon={<CheckCircleIcon />} />
                )}

                {/*Show "Failed" with retry/cancel if chunk error */}
                {file.status === 'error' && file.hasChunkError && (
                    <Box display="flex" alignItems="center" gap={1}>
                        <Chip label="Failed" color="error" icon={<ErrorIcon />} />
                        <Button
                            variant="outlined"
                            size="small"
                            color="primary"
                            onClick={() => handleRetry(file)}
                            startIcon={<ReplayIcon />}
                        >
                            Retry
                        </Button>
                        <Button
                            variant="outlined"
                            size="small"
                            color="secondary"
                            onClick={() => handleCancel(file.name)}
                        >
                            Cancel
                        </Button>
                    </Box>
                )}
            </Box>


            {file.showProgressBar && (
                <Box width="100%" mt={1}>
                    <LinearProgress
                        variant="determinate"
                        value={file.progress}
                        color={file.status === 'uploaded' ? 'info' : 'warning'}
                        sx={{ transition: 'width 0.3s ease-in-out' }}
                    />
                    <Typography variant="caption" color="textSecondary" align="right">
                        {`${Math.round(file.progress)}%`}
                    </Typography>
                </Box>
            )}
        </ListItem>
    ));

    return (
        <Box className="upload-content">
            {/* Title */}
            <Typography variant="h4" gutterBottom>
                Upload
            </Typography>

            {/* Upload Area */}
            <div
                className="drop-zone"
                onClick={() => fileInputRef.current?.click()}
                onDragOver={(e) => e.preventDefault()}
                onDrop={handleDrop}
            >
                <CloudUploadIcon style={{ fontSize: 48, color: '#1976d2', marginBottom: '8px' }} />
                <p>
                    <strong>Drag & drop files here</strong> or{' '}
                    <span className="clickable">Browse Files</span>
                </p>
                <input
                    type="file"
                    multiple
                    accept=".pdf,.csv,.txt"
                    ref={fileInputRef}
                    onChange={handleFileChange}
                    style={{ display: 'none' }}
                />
            </div>
            {/* File List */}
            <List sx={{ mt: 3 }}>
                {files.map((file) => (
                    <FileRow
                        key={file.uuid}
                        file={file}
                        handleRetry={handleRetry}
                        handleCancel={handleCancel}
                    />
                ))}
            </List>
            <Dialog open={!!currentDuplicate}>
                <DialogTitle>File already exists</DialogTitle>
                <DialogContent>
                    <Typography>
                        A file named <strong>{currentDuplicate?.name}</strong> already exists. What would you like to do?
                    </Typography>
                </DialogContent>
                <DialogActions>
                    <Button onClick={handleReplace}>Replace</Button>
                    <Button onClick={handleKeepBoth}>Keep Both</Button>
                    <Button onClick={handleSkip}>Skip</Button>
                </DialogActions>
            </Dialog>
        </Box>
    );
};

export default Upload;
