import { useEffect, useState } from 'react';
import {
  Box,
  Typography,
  Paper,
  Table,
  TableHead,
  TableRow,
  TableCell,
  TableBody,
  Chip,
  Tooltip,
} from '@mui/material';
import CheckCircleIcon from '@mui/icons-material/CheckCircle';
import ErrorIcon from '@mui/icons-material/Error';
import HourglassEmptyIcon from '@mui/icons-material/HourglassEmpty';
import '../styles/dashboard.scss';

interface FileMeta {
  id: number;
  file_name: string;
  file_type: string;
  size: number;
  status: string;
  upload_time: string;
  original_name:string;
}

const Dashboard = () => {
  const [files, setFiles] = useState<FileMeta[]>([]);
  const API_URL = import.meta.env.VITE_API_URL;

  // Fetch files from backend
  useEffect(() => {
    fetch(`${API_URL}/api/files`, {
      headers: {
        Authorization: `Bearer ${localStorage.getItem("authToken") || ""}`,
      },
    })
      .then((res) => res.json())
      .then((data) => {
        setFiles(Array.isArray(data) ? data : []);
      })
      .catch((err) => {
        console.error("Failed to fetch files:", err);
      });
  }, []);

  // Calculate total size in MB
  const totalSizeMB = (files.reduce((acc, f) => acc + f.size, 0) / 1024 / 1024).toFixed(2);

  return (
    <Box className="dashboard-content" p={3}>
      {/* Page Title */}
      <Typography variant="h4" gutterBottom>
        Dashboard
      </Typography>

      {/* Summary Cards using Box */}
      <Box display="flex" gap={2} flexWrap="wrap" mb={3}>
        <Box flex="1 1 300px">
          <Paper elevation={2} sx={{ p: 2 }}>
            <Typography variant="subtitle1">Total Files Uploaded</Typography>
            <Typography variant="h5">{files.length}</Typography>
          </Paper>
        </Box>
        <Box flex="1 1 300px">
          <Paper elevation={2} sx={{ p: 2 }}>
            <Typography variant="subtitle1">Total Files Size</Typography>
            <Typography variant="h5">{totalSizeMB} MB</Typography>
          </Paper>
        </Box>
      </Box>

      {/* Recent Uploads Table */}
      <Typography variant="h6" gutterBottom>
        Recent Uploads
      </Typography>
      <Paper elevation={1}>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>Filename</TableCell>
              <TableCell>Status</TableCell>
              <TableCell>Size</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {files.map((file) => (
              <TableRow key={file.id}>
                <TableCell>{file.original_name}</TableCell>
                <TableCell>
                  <Tooltip title={`Last updated: ${file.upload_time}`}>
                    {file.status === "Completed" ? (
                      <Chip icon={<CheckCircleIcon />} label="Uploaded" color="success" />
                    ) : file.status === "ExtractionSkipped" ? (
                      <Chip icon={<CheckCircleIcon />} label="Uploaded" color="success" />
                    )
                    : file.status === "error" ? (
                      <Chip icon={<ErrorIcon />} label="Failed" color="error" />
                    ) : (
                      <Chip icon={<HourglassEmptyIcon />} label="Pending" color="warning" />
                    )}
                  </Tooltip>
                </TableCell>


                <TableCell>{(file.size / 1024).toFixed(1)} KB</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </Paper>
    </Box>
  );
};

export default Dashboard;
