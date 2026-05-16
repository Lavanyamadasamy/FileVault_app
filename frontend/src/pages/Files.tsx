import { useState, useEffect } from 'react';
import {
    Box,
    Typography,
    Paper,
    TextField,
    Table,
    TableHead,
    TableRow,
    TableCell,
    TableBody,
    IconButton,
    Snackbar,
    Alert,
} from '@mui/material';
import VisibilityIcon from '@mui/icons-material/Visibility';
import DownloadIcon from '@mui/icons-material/Download';
import '../styles/files.scss';

interface FileMeta {
    id: number;
    file_name: string;
    file_type: string;
    size: number;
    upload_time: string;
    original_name: string;
}

const Files = () => {
    const [files, setFiles] = useState<FileMeta[]>([]);
    const [searchQuery, setSearchQuery] = useState('');
    const [toastOpen, setToastOpen] = useState(false);
    const [allFiles, setAllFiles] = useState<FileMeta[]>([]);
    const API_URL = import.meta.env.VITE_API_URL;

    // Enrich search results with metadata from full file list
    const enrichSearchResults = (searchResults: { file_name: string }[], allFiles: FileMeta[]) => {
        const normalizedSearchNames = searchResults.map(r => r.file_name.trim().toLowerCase());
        return allFiles.filter(f => normalizedSearchNames.includes(f.file_name.trim().toLowerCase()));
    };

    // Fetch all files on mount
    useEffect(() => {
        fetchFiles();
    }, []);

    const fetchFiles = () => {
        fetch(`${API_URL}/api/files`, {
            headers: {
                Authorization: `Bearer ${localStorage.getItem('authToken') || ''}`,
            },
        })
            .then((res) => res.json())
            .then((data) => {
                setFiles(Array.isArray(data) ? data : []);
                setAllFiles(Array.isArray(data) ? data : []);
            })
            .catch((err) => {
                console.error('Failed to fetch files:', err);
            });
    };
    const handleSearchChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        const value = e.target.value;
        setSearchQuery(value);

        const trimmed = value.trim();

        if (trimmed === '') {
            setFiles(allFiles); // fallback to full list
            setToastOpen(false); // Hide toast if user clears search
            return;
        }

        fetch(`${API_URL}/api/search?q=${encodeURIComponent(trimmed)}`, {
            headers: {
                Authorization: `Bearer ${localStorage.getItem("authToken") || ""}`,
            },
        })
            .then(res => res.json())
            .then(data => {
                if (!Array.isArray(data) || data.length === 0) {
                    setFiles([]);
                    setToastOpen(true); // Show toast only if truly empty
                    return;
                }

                const enriched = enrichSearchResults(data, allFiles);
                setFiles(enriched);
                setToastOpen(enriched.length === 0); // Only show toast if enriched results are empty
            })
            .catch(err => {
                console.error("Search failed:", err);
            });
    };

    // Preview file
    const handlePreview = (filename: string) => {
        console.log("handlePreview", filename);
        window.open(`${API_URL}/api/files/preview/${filename}`, '_blank');
    };

    // Download file
    const handleDownload = async (filename: string) => {
        try {
            const res = await fetch(`${API_URL}/api/files/${filename}/download`, {
                method: 'GET',
                headers: {
                    Authorization: `Bearer ${localStorage.getItem('authToken') || ''}`,
                },
            });

            if (!res.ok) throw new Error('Download failed');

            const blob = await res.blob();
            const url = window.URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = filename;
            a.click();
            window.URL.revokeObjectURL(url);
        } catch (err) {
            console.error('Download error:', err);
        }
    };

    return (
        <Box className="files-content" p={3}>
            {/* Page Title */}
            <Typography variant="h4" gutterBottom>
                Files
            </Typography>

            {/* Search Bar */}
            <Box display="flex" gap={2} mb={3}>
                <TextField
                    label="Search files"
                    variant="outlined"
                    fullWidth
                    value={searchQuery}
                    onChange={(e) => handleSearchChange(e as React.ChangeEvent<HTMLInputElement>)}
                />
            </Box>

            {/* Files Table */}
            <Paper elevation={1}>
                <Table>
                    <TableHead>
                        <TableRow>
                            <TableCell>File Name</TableCell>
                            <TableCell>Size</TableCell>
                            <TableCell align="center">Actions</TableCell>
                        </TableRow>
                    </TableHead>
                    <TableBody>
                        {files.map((file) => (
                            <TableRow key={file.id}>
                                <TableCell>{file.original_name}</TableCell>
                                <TableCell>{(file.size / 1024).toFixed(1)} KB</TableCell>
                                <TableCell align="center">
                                    <IconButton
                                        color="primary"
                                        onClick={() => handlePreview(file.file_name)}
                                    >
                                        <VisibilityIcon />
                                    </IconButton>
                                    <IconButton
                                        color="secondary"
                                        onClick={() => handleDownload(file.file_name)}
                                    >
                                        <DownloadIcon />
                                    </IconButton>
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </Paper>

            {/* Toast for empty search */}
            {files.length === 0 && (
                <Snackbar
                    open={toastOpen}
                    autoHideDuration={4000}
                    onClose={() => setToastOpen(false)}
                    anchorOrigin={{ vertical: 'top', horizontal: 'center' }}
                >
                    <Alert severity="info" onClose={() => setToastOpen(false)} sx={{ width: '100%' }}>
                        No records found
                    </Alert>
                </Snackbar>
            )}

        </Box>
    );
};

export default Files;
