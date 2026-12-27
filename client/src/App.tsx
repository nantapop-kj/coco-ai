import type { JSX } from 'react';
import logo from '@/assets/logo.svg';
import './App.css';

export const App = (): JSX.Element => {
  return (
    <img src={logo} alt="coco-ai" height={40} />
  )
};
